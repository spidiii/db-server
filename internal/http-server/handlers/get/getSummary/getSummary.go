package getsummary

import (
	"log/slog"
	"net/http"
	"steam-db/internal/domain"
	"steam-db/internal/lib/logger/sl"
	"steam-db/internal/templates"

	"github.com/go-chi/chi/v5/middleware"
)

type GeterSummary interface {
	GetSummary() ([]domain.ItemSummary, error)
}



func New (log *slog.Logger, getSummary GeterSummary) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.get.getSummary.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		resTable, err := getSummary.GetSummary() 
		if err != nil {
			log.Error("failed to get data", sl.Err(err))
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		err = templates.Summary.ExecuteTemplate(w, "summary", resTable)
		if err != nil {
			log.Error("template execution failed", sl.Err(err))
			http.Error(w, "Ошибка формирования страницы", http.StatusInternalServerError)
			return
		}

		
	}
}


