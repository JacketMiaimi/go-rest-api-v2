package redirect

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	resp "go.mod/internal/lib/api/response"
	"go.mod/internal/lib/logger/sl"
	"go.mod/internal/storage/storage"
)


type URLGetter interface {
	GetURL(alias string) (string, error)
}

//go:generate mockgen -source=redirect.go -destination=mock/redirect.go


func New(log *slog.Logger, urlGetter URLGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.redirect.redirect.New"	

		log := log.With(
			slog.String("op", op),
			slog.String("request id", middleware.GetReqID(r.Context())),
		)


		// Роутер chi позволяет:
		// получать GET-параметры по их именнам
		// Имена определяются при добавление хэндлера в роутер, это будет ниже. 
		alias := chi.URLParam(r, "alias")
		if alias == ""{
			log.Info("alias is empty")

			render.JSON(w, r, resp.Error("not found"))

			return 
		}

		// Находим URL по алиасу в бд
		resURL, err := urlGetter.GetURL(alias)
		if errors.Is(err, storage.ErrURLNotFound){
			log.Info("url not found", "alias", alias)

			render.JSON(w, r, resp.Error("not found"))
		
			return 
		}

		if err != nil {
			// Не удалось осуществить поиск 
			log.Error("failed to get url", sl.Err(err))

			render.JSON(w, r, resp.Error("internal error"))
			
			return 
		}

		log.Info("got url", slog.String("url", resURL))

		// Делаем редирект на найденный URL
		http.Redirect(w, r, resURL, http.StatusFound)
	}
}