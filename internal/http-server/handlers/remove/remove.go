package remove

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	resp "go.mod/internal/lib/api/response"
	"go.mod/internal/lib/logger/sl"
	"go.mod/internal/storage/storage"
)

type DelURL interface {
	DelURL(alias string) error
}

func New(log *slog.Logger, delURL DelURL) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.remove.remove.New"

		// Логи 
		log := log.With(
			slog.String("op", op),
			slog.String("request id", middleware.GetReqID(r.Context())),
		)

		// Проверка есть ли alias 
		alias := chi.URLParam(r, "alias")
		if alias == ""{
			log.Info("alias is empty")

			render.JSON(w, r, resp.Error("not found"))
		
			return 
		}

		// Находим в бд и удаляем 
		err := delURL.DelURL(alias)
		if errors.Is(err, storage.ErrURLNotFound){
			log.Info("alias not delete", "alias", alias)

			render.JSON(w, r, resp.Error("Error deletion"))

			return 
		}

		if err != nil{
			log.Error("failed to delete alias", sl.Err(err))

			render.JSON(w, r, resp.Error("internal error"))

			return 
		}

		log.Info("alias deleted is successful")

		// Редирект 
		http.Redirect(w, r, fmt.Sprintln("alias deleted is successful"), http.StatusFound)
	}}