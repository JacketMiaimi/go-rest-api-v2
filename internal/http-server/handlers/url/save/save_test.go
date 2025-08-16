package save_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.mod/internal/http-server/handlers/url/save"
	URLSaverGomock "go.mod/internal/http-server/handlers/url/save/mock"
	_ "go.mod/internal/http-server/handlers/url/save/mock"
	slogDiscard "go.mod/internal/lib/logger/handlers/slogdiscard"
	"go.uber.org/mock/gomock"
	// mock_save "go.mod/internal/http-server/handlers/url/save/mock"
)

func TestSaveHandler(t *testing.T) {
	cases := []struct {
		name      string // Имя теста
		alias     string // Отправляемый alias (входые данные, который идут в json)
		url       string // Отправляемый URL (json)
		respError string // Какую ошибку мы должны получить? (Ошибка хэндлера в теле ответа)
		mockError error  // Ошибку, которую вернёт мок (SaveURL)
	}{
		{
			name:  "Success",
			alias: "test_alias",
			url:   "https://google.com",
			// Тут поля respError и mockError оставляем пустыми,
			// т.к. это успешный запрос
		},
		// Другие кейсы ...
				{
			name:  "Success_2",
			alias: "test_alias_2",
			url:   "https://www.youtube.com/",
		},
		{
			name:      "EmptyURL",
			alias:     "alias_only",
			url:       "",
			respError: "Key: 'Request.URL' Error:Field validation for 'URL' failed on the 'required' tag",
		},
		{
			name:      "EmptyAlias",
			alias:     "",
			url:       "URL_only",
			respError: "Key: 'Request.URL' Error:Field validation for 'URL' failed on the 'url' tag",
		},
	}

	// Разделяем тесты на подтесты. Каждый подтест получает свое имя
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Создаем контролер мока сервиса
			c := gomock.NewController(t)
			defer c.Finish() // В доке сказано, что для каждого теста нужно создовать контролер и финишировать его по выполнению теста

			// Создаем мок
			urlSaverMock := URLSaverGomock.NewMockURLSaver(c)

			// Если ожидается успешный ответ, значит к моку точно будет вызов
			// Либо даже если в ответе ожидаем ошибку,
			// но мок должен ответить с ошибкой, к нему тоже будет запрос:
			if tc.respError == "" || tc.mockError != nil { // Либо успешный ответ, либо ошибка
				urlSaverMock.EXPECT().SaveURL(tc.url, tc.alias).Return(int64(1), tc.mockError).Times(1)
				// EXPECT() - мок ожидает, что будет вызов этого метода
				// SaveURL(...) - вызов аргументов из текущего теста
				// Return(int64(1), error) - возвращаемое значение id - 1 и ошибка, которая подстовляется из tc mockError
				// .Times(1) - метод должен вызваться 1 раз
			}

			// Создаем наш хэндлер (заглушка)
			handler := save.New(slogDiscard.NewDiscardLogger(), urlSaverMock)

			// Формируем тело запроса
			input := fmt.Sprintf(`{"url": "%s", "alias": "%s"}`, tc.url, tc.alias)

			// Создаем объект запроса
			// NewRequest - создает http-запрос вручную (для теста)
			req, err := http.NewRequest(http.MethodPost, "/save", bytes.NewReader([]byte(input))) // post, url (хэнлер будет проверять часть маршрута), тело запроса, переданное как поток байт
			// input - json, которого мы превращаем в байты и оборочиваем в reader (нужно для тела запроса)

			require.NoError(t, err)
			// проверка из библиотеки Testify. Если err не nil, упади с ошибкой и выведи сообщение
			// require - останавливает тест, если произойдет ошибка

			// Создаем ResponseRecorder для записи ответа хэндлера (регистр ответа)
			rr := httptest.NewRecorder()
			// Обрабатываем запрос, записывая ответ в рекордер
			handler.ServeHTTP(rr, req)

			// Проверяем, что статус ответа корректный
			require.Equal(t, rr.Code, http.StatusOK) // Проверка на 200 OK

			body := rr.Body.String() // Получаем тело ответа как строку

			var resp save.Response // Создаем ответ

			// Анмаршаллим тело, и проверяем что при этом не возникло ошибок
			require.NoError(t, json.Unmarshal([]byte(body), &resp)) // разбираем json в структуру save.Response

			// Проверяем наличие требуемой ошибки в ответе
			require.Equal(t, tc.respError, resp.Error)

			// Другие проверки

		})
	}
}
