// Кастомизация логов

package slogpretty

import (
	"context"
	"encoding/json"
	"io"
	stdLog "log"

	"github.com/fatih/color"
	"golang.org/x/exp/slog"
)

// PrettyHandlerOptions Это обёртка над обычными slog.HandlerOptions,
// чтобы можно было удобно передавать параметры в наш кастомный обработчик логов.
type PrettyHandlerOptions struct {
	SlogOpts *slog.HandlerOptions
}

type PrettyHandler struct { // Структура симпатичный хэндлер
	opts         PrettyHandlerOptions // Наша обертка, кастомные настройки
	slog.Handler                      // Interface, который мы еще должны реализовать, json-логгер
	l            *stdLog.Logger       // Наш логер, для вывода в консоль
	attrs        []slog.Attr          // Атрибуты, добавляемые при вызове WithAttrs
}

// NewPrettyHandler - метод на структуре, куда писать output (консоль)
func (opts PrettyHandlerOptions) NewPrettyHandler(out io.Writer) *PrettyHandler { // Новый симпатичный хэндлер
	h := &PrettyHandler{
		// Создает json логгер, для совместимости
		Handler: slog.NewJSONHandler(out, opts.SlogOpts),
		l:       stdLog.New(out, "", 0),
	}

	return h
}

// Handle - Основная функция, которая красиво обрабатывает
func (h *PrettyHandler) Handle(_ context.Context, r slog.Record) error {
	// Получаем строку уровня и добавляем ":"
	level := r.Level.String() + ":"

	// Определяет цвета по уровню
	switch r.Level {
	case slog.LevelDebug:
		level = color.MagentaString(level) // Пурпурный
	case slog.LevelInfo:
		level = color.BlueString(level) // Синий
	case slog.LevelWarn:
		level = color.YellowString(level) // Желтый
	case slog.LevelError:
		level = color.RedString(level) // Красный
	}

	// Сброс атрибутов в карту

	// Создаем map, в который запишем все атрибуты "ключ: значение"
	fields := make(map[string]interface{}, r.NumAttrs())

	r.Attrs(func(a slog.Attr) bool {
		fields[a.Key] = a.Value.Any()

		return true
	})
	// Пробегаем по атрибутам текущей записи (slog.Info("msg", "key", "val")) и добавляем в fields.

	for _, a := range h.attrs {
		fields[a.Key] = a.Value.Any()
	}
	//  Добавляем глобальные атрибуты, заданные через WithAttrs.

	var b []byte
	var err error

	if len(fields) > 0 {
		b, err = json.MarshalIndent(fields, "", "  ")
		if err != nil {
			return err
		}
	}

	//Если есть атрибуты:
	//Превращаем их в красиво отформатированный JSON (json.MarshalIndent)
	//Если ошибка — возвращаем её.

	timeStr := r.Time.Format("[15:05:05.000]")
	//Получаем время лог-сообщения в формате "[часы:минуты:секунды.миллисекунды]".
	msg := color.CyanString(r.Message)

	h.l.Println(
		timeStr,
		level,
		msg,
		color.WhiteString(string(b)),
	)
	//Время
	//Уровень (цветной)
	//Сообщение (голубое)
	//JSON с атрибутами (белым)

	return nil
}

func (h *PrettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &PrettyHandler{
		Handler: h.Handler,
		l:       h.l,
		attrs:   attrs,
	}
}

//Возвращает копию PrettyHandler, где добавлены глобальные атрибуты.
//Пример: можно задать "app": "frontend" — и он будет в каждом логе.

func (h *PrettyHandler) WithGroup(name string) slog.Handler {
	// TODO: implement
	return &PrettyHandler{
		Handler: h.Handler.WithGroup(name),
		l:       h.l,
	}
}

//— Пока просто пробрасывает WithGroup во внутренний Handler, но сам PrettyHandler не учитывает группу.
//Можно доработать, если нужно группировать ключи (например, user.id, user.name).
