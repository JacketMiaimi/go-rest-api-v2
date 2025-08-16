// Package storage Подключение к базе
// Инициализация (создание таблицы при первом запуске)
package storage

import "errors"

var (
	ErrURLNotFound = errors.New("url not found")
	ErrURLExists   = errors.New("url exists")
)
