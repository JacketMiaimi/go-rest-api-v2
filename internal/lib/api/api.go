// Функция, которая возвращает из заголовка новый адрес (Location) и возвращает его
// Location - это заголовок, который содержит новый URL, на который происходит переадресация 
package api

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrInvalidStatusCode = errors.New("Invalid status code") // Кастомная ошибка 
)

// GetRedirect returns the final URL after redirection (перенаправление).
func GetRedirect(url string) (string,error){
	const op = "api.GetRedirect"

	// Создание клинта 
	client := &http.Client{ // Объект, который отправляет HTTP-запросы
		CheckRedirect: func(req *http.Request, via []*http.Request) error { // это функция, которую Go вызывает при попытки перейти по редиректу (перенаправлению)
			return http.ErrUseLastResponse // stop after 1st redirect | (говорт: "не переходи по редиректу, просто верни ответ как есть")
			// Это позволяет не следовать за редиректами, а получить только первый ответ с кодом 302 (страница на другом адресеы)
		},
	}

	resp, err := client.Get(url) // Делает Get запрос по указанному URL
	// resp - ответ сервера 
	if err != nil {
		return "", err
	}

	defer func ()  {_ = resp.Body.Close()}() // закрывает тело ответа, чтобы не утекла память. А также игнорируем ошибку закрытия

	if resp.StatusCode != http.StatusFound {
		return "", fmt.Errorf("%s: %w: %d", op, ErrInvalidStatusCode, resp.StatusCode)
	}

	return resp.Header.Get("Location"), nil // попытка получить заголовок "Location"
}