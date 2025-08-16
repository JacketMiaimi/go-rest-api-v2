// Обработчик сброса
// Логгер будет игнорировать все сообщение, которые мы в него отправляем. Нужно при (юнит) тестах
// Проще говоря это заглушка, которая реализует все методы интерфейса и удовлетворяет эти интерфейсы, что бы sl_slog.New принял интерфейс sl_slog.Handler

package slogDiscard

import (
	"context" // все методы sl_slog.Handler используют его
	"log/slog"
)

// DiscardHandler реализует все методы, значит он удовлетворяет sl_slog.Handler интерфейсу

type DiscardHandler struct{} // Наша будущая заглушка

func NewDiscardLogger() *slog.Logger { // Новый регистр сброса // Сама функция, которая возвращает нашу заглушку
	return slog.New(NewDiscardHandler())
}

func NewDiscardHandler() *DiscardHandler {
	return &DiscardHandler{}
}

// Handle обрабатывает лог-сообщение
func (h *DiscardHandler) Handle(_ context.Context, _ slog.Record) error {
	return nil // возвращаем nil, т.е. ничего не делаем
}

func (h *DiscardHandler) WithAttrs(_ []slog.Attr) slog.Handler {
	// Возвращает тот же обработчик, так как нет атрибутов для сохранения
	return h
}

func (h *DiscardHandler) WithGroup(_ string) slog.Handler {
	// Вообще это нужно для объединение логов, но мы пишем его для реализации методов, как для галочки
	return h
}

func (h *DiscardHandler) Enabled(_ context.Context, _ slog.Level) bool {
	// Выключаем любые уровни логов (Info, Debug) будут игнорироваться
	return false
}
