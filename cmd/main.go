package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.mod/internal/config"
	"go.mod/internal/http-server/handlers/redirect"
	"go.mod/internal/http-server/handlers/remove"
	"go.mod/internal/http-server/handlers/url/save"
	mwlogger "go.mod/internal/http-server/middleware/logger"
	"go.mod/internal/lib/logger/sl"
	"go.mod/internal/storage/sqlite"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {

	// TODO: конфигурация (cleanenv)

	// Загружаем cfg
	cfg := config.MustLoad()

	// TODO: sl_slog - логирование

	log := setupLogger(cfg.Env) // устанавливаем в логер наш yaml файл

	log = log.With(slog.String("env", cfg.Env)) // К каждому сообщению будет добавляться поле с информацией о текущем окружение

	log.Info("starting url-shortener")
	log.Info("initializing server", slog.String("address", cfg.Address)) // Помимо сообщений выведен параметр с адресом

	// TODO: SQLite

	storage, err := sqlite.New(cfg.StoragePath)
	if err != nil {
		log.Error("failed to init storage (ошибка пути к бд)", sl.Err(err))
		os.Exit(1) // Сразу завершает работу программы
	}

	// TODO: chi и Middleware
	router := chi.NewRouter()

	router.Use(middleware.RequestID) // Добавляет ID ко всем запросам
	router.Use(middleware.Logger)    // Логирует информацию о каждом запросе
	router.Use(middleware.Recoverer) // Ловит паники, что бы приложение не упало
	router.Use(middleware.URLFormat) // Позволяет обрабатывать запросы с разными расширениями URL | {alias}

	// Потом мы пишем свой middleware.Logger, что бы не было проблем сборов логов
	router.Use(mwlogger.New(log))


	// Создаем еще один роутер
	// Делаем новую логику - авторизацию 
	// BasicAuth - простая авторизация, где логин и пароль 
	router.Route("/url", func(r chi.Router) {
		r.Use(middleware.BasicAuth("url-shortener", map[string]string{
			cfg.HTTPServer.User: cfg.HTTPServer.Password,
		}))

		// SAVE
		r.Post("/", save.New(log, storage))
		// /url/

		// TODO: Сделать delete и *покрыть тестами 
		// TODO: Подключить delete
	})

	// Мы в функциях New создали интерфейс с методом, чтобы при добавление стораджа в функцию мы могли обращаться к бд. То есть мы удовлетворяем интерфейс в sqlite, соответсвенно мы можем его использовать

	// GET
	router.Get("/{alias}", redirect.New(log, storage))
	// Dell
	router.Delete("/del/{alias}", remove.New(log, storage))


	log.Info("starting server", slog.String("address", cfg.Address))

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,                 // есть совместисть с router, также это хендлер
		ReadTimeout:  cfg.HTTPServer.Timeout, // время прочитать запрос
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Error("failed to stat sever")
	}

	log.Error("server stoped")

}

func setupLogger(env string) *slog.Logger { // Создание логгера
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})) // Описывает все подробно
	case envDev:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})) // Уже меньше
	}

	return log
}
