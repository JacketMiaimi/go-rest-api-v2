// Структура save. Здесь мы получаем ссылку и alias, а так же их выводим.

package save

import (
	"errors"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator"
	resp "go.mod/internal/lib/api/response"
	"go.mod/internal/lib/logger/sl"
	"go.mod/internal/lib/random"
	"go.mod/internal/storage/storage"
	"io"
	"log/slog"
	"net/http"
)

type Request struct {
	URL   string `json:"url" validate:"required,url"` // для валидация(обязательно для заполнение, значение должно быть валидным URL(http://))
	Alias string `json:"alias,omitempty"`             // omitempty - значение пустое, то оно будет пропущено
}

type Response struct {
	resp.Response
	Alias string `json:"alias"`
}

// Зачем alias в ответе ? Если человек не указал alias в запросе, то мы его сгенерируем
// Так же есть привычный Status и Error в ответе. Он есть в каждом api сервесе. Значит, есть смысл вынести его в общий пакет. Также для краткости

const aliasLength = 6

// URLSaver - этот хендлен будет сохранять полученные URL-строки, поэтому ему нужен Storage, а точнее его метод - SaveURL


//go:generate mockgen -source=save.go -destination=mock/save.go
// -source - указывает на файл, для которого будут сгенерированы моки 
// -destination - указывает папку, в которой будут сохранены сгенерированные моки 
// go generate -v ./... - сгенерировать через консоль 




type URLSaver interface {
	SaveURL(urlToSave string, alias string) (int64, error)
}

// New - для самого получение используем конструктор - функции New.
func New(log *slog.Logger, urlSaver URLSaver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// поле для отследивание ошибки 
		const op = "handlers.url.save.New"

		// Добавляем поля op и request_id к текущему логгеру. | Это нам поможет в будущем.
		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		// Создаем объект запроса и анмаршалим в него запрос
		var req Request

		// Преобразуем в структуру запрос 
		err := render.DecodeJSON(r.Body, &req)
		if errors.Is(err, io.EOF) {
			// Такую ошибку встретим, если получили запрос с пустым телом
			// Обработаем её отдельно
			log.Error("request body is empty")

			render.JSON(w, r, resp.Error("to decode request"))

			return
		}

		if err != nil {
			log.Error("failed to decode request body", sl.Err(err))

			render.JSON(w, r, resp.Error("failed to decode request"))

			return
		}

		// Лучше больше логов, чем меньше - лишнее мы легко сможем почистить,
		// При необходимости. А вот недостоющую информацию мы уже получим.

		log.Info("request body decode", slog.Any("req", req))

		// Создаем новый валидатор
		// И передаем в него структуру, которую нужно провалидировать
		if err := validator.New().Struct(req); err != nil {
			// Приводим ошибку к типу ошибки валидации и возвращает ошибку такого типа
			validateErr := err.(validator.ValidationErrors)

			log.Error("invalid request", sl.Err(err))

			// формирует запрос, где наша структура
			render.JSON(w, r, resp.Error(validateErr.Error()))

			return
		}

		// Проверка на alias, если он пустой - то генерируем
		alias := req.Alias
		if alias == "" {
			alias = random.NewRandomAlias(aliasLength)
		}

		// Осталось сохранить URL и alias, а после - вернуть ответ сообщение об успехе
		id, err := urlSaver.SaveURL(req.URL, alias)
		if errors.Is(err, storage.ErrURLExists) {
			// Отдельно обрабатывает ситуацию
			// Когда запись с таким Alias уже существует
			log.Info("url already exists", slog.String("url", req.URL))

			render.JSON(w, r, resp.Error("url already exists"))

			return
		}
		if err != nil {
			log.Error("failed to add url", sl.Err(err))

			render.JSON(w, r, resp.Error("failed to add url"))

			return
		}

		log.Info("url added", slog.Int64("id", id))

		responseOk(w, r, alias)
	}
}

func responseOk(w http.ResponseWriter, r *http.Request, alias string) {
	render.JSON(w, r, Response{
		Response: resp.OK(),
		Alias:    alias,
	})
}
