package form

import (
	"log/slog"
	"net/http"
	"steam-db/internal/lib/logger/sl"
	"steam-db/internal/templates"

	"github.com/go-chi/chi/middleware"
)

func New (log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handler.add.form.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		err := templates.Form.ExecuteTemplate(w, "form", nil)
		if err != nil {
			log.Error("template execution failed", sl.Err(err))
			http.Error(w, "Ошибка формирования страницы", http.StatusInternalServerError)
			return
		}
	}
}