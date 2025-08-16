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
	resp "go.mod/internal/lib/api/response"
	slogDiscard "go.mod/internal/lib/logger/handlers/slogdiscard"
	"go.uber.org/mock/gomock"
)

func TestURLSaver(t *testing.T){
	var testCase = []struct{
		name string
		url string
		alias string
		errorJson string
		errorGoMock error
	}{
		{
			name: "first test case",
			url: "https://google.com",
			alias: "google",
		},
	}

	for _, tc := range testCase{
		t.Run(tc.name, func(t *testing.T) {
			// Создаем новый контроллер mock объектов; он управляет их жизненным циклом 
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			// Создаем мок 
			gomockURL := URLSaverGomock.NewMockURLSaver(ctrl)

			// Проверка на 2 события
			if tc.errorJson == "" || tc.errorGoMock != nil{
				gomockURL.EXPECT().SaveURL(tc.url, tc.alias).Return(int64(1), tc.errorGoMock).Times(1)
			}

			// Вызов кастом хэндлера, что бы не ссорил логами
			handler := save.New(slogDiscard.NewDiscardLogger(), gomockURL)

			// Формируем тело запроса
			input := fmt.Sprintf("url: %s, alias: %s", tc.url, tc.alias)

			// Объект запроса
			req, err := http.NewRequest("save", "/save", bytes.NewReader([]byte(input)))

			// Проверка на ошибку, обработка
			require.NoError(t, err)

			// Создаем регистор ответа ResponseWriter 
			rr := httptest.NewRecorder()

			// Обрабатываем объект запроса
			handler.ServeHTTP(rr, req)

			// Определяем статус ok
			require.Equal(t, rr.Code, http.StatusOK)

			// Переводим тело в стринг
			body := rr.Body.String()

			// Делаем ответ 
			var resp resp.Response

			require.NoError(t, json.Unmarshal([]byte(body), &resp))
		
			// Проверяем наличие ошибки
			require.Equal(t, tc.errorJson, tc.errorGoMock)

			// Другие проверки
		})
	}
}