package tests

import (
	"net/url"
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/gavv/httpexpect/v2"
	"go.mod/internal/http-server/handlers/url/save"
	"go.mod/internal/lib/random"
)

const (
	host = "localhost:8080"
)

func TestURLShortener_HappyPath(t *testing.T){
	// Универсальный способ создание URL
	u := url.URL{
		Scheme: "http",
		Host: host,
	}

	// Создание клиент httpexpect 
	e := httpexpect.Default(t, u.String())

	e.POST("/url"). // Отправляем POST-запрос, путь - '/url'
		WithJSON(save.Request{ // Формируем тело запроса
			URL:gofakeit.URL(), // Генерируем URL
			Alias: random.NewRandomAlias(10), // Генерируем случайную строку	
		}).
		WithBasicAuth("user", "pass"). // Добавляем к запросу креды авторизации 
		Expect(). // Далее перечисляем наши ожидания от ответа 
		Status(200). // Код должен быть 200
		JSON().Object(). // Получаем JSON-объект тела ответа 
		ContainsKey("alias") // Проверяем, что в нем есть ключ 'alias'
}