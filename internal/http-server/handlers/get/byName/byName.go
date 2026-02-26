package byname

import (
	"log/slog"
	"net/http"
	"steam-db/internal/domain"
	"steam-db/internal/lib/logger/sl"
	"steam-db/internal/templates"
	"strings"
	"github.com/go-chi/chi/v5/middleware"
)

type GeterbyName interface {
	GetByName(name string) ([]domain.Item, error)
}



func New (log *slog.Logger, GetByName GeterbyName) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.get.byName.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		name := strings.Split(r.URL.Path,"/")
		log.Info("asd", slog.String("name",r.URL.Path))

		resTable, err := GetByName.GetByName(name[len(name) - 1]) 

		if err != nil {
			log.Error("failed to get data", sl.Err(err))
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		err = templates.ByName.ExecuteTemplate(w, "byName", resTable)
		if err != nil {
			log.Error("template execution failed", sl.Err(err))
			http.Error(w, "Ошибка формирования страницы", http.StatusInternalServerError)
			return
		}
		
	}
}