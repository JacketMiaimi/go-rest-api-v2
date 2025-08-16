// Пишем свой middleware логер

package mwlogger

import (
	"github.com/go-chi/chi/v5/middleware"
	"log/slog"
	"net/http"
	"time"
)

func New(log *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		log = slog.With(
			slog.String("component", "middleware/logger"),
		)
		log.Info("Logger middleware enabled")

		// Код обработчика
		fn := func(w http.ResponseWriter, r *http.Request) {
			// Собирает исходную информацию о запросе
			entry := slog.With(
				slog.String("method", r.Method),
				slog.String("url_path", r.URL.Path),
				slog.String("remote_addr", r.RemoteAddr),
				slog.String("user_agent", r.UserAgent()),
				slog.String("request_ID", middleware.GetReqID(r.Context())),
			)

			// Создаем обертку вокруг http.ResponseWriter. Для получения сведение об ответе
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

			// Время, момент получение запроса
			t1 := time.Now()

			// Возвращаем логи, которые уже готовы и возвращены после окончание функции
			defer func() {
				entry.Info("request enabled",
					slog.Int("status", ww.Status()),
					slog.Int("byte", ww.BytesWritten()),
					slog.String("", time.Since(t1).String()),
				)
			}()
			// Передаем следующему обработчику цепочку middleware
			next.ServeHTTP(ww, r)
		}
		// Возвращаем созданный выше обработчик, приведя его к типу http.HandlerFunc
		return http.HandlerFunc(fn)
	}
}
