package configsender

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"steam-db/internal/domain"
	resp "steam-db/internal/lib/api/response"
	"steam-db/internal/lib/logger/sl"

	"github.com/go-chi/chi/middleware"
)

type Item struct {
	Name        string  `json:"name"`
	PriceBuying float64 `json:"price_buying"`
}

type Result struct {
	Items []Item `json:"items"`
}

type Sender interface {
	GetSummary() ([]domain.ByuingRule, error)
}

type Response struct {
	resp.Response
}

func New(log *slog.Logger, sender Sender) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.get.configsender.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		resTable, err := sender.GetSummary()
		if err != nil {
			log.Error("failed to get data", sl.Err(err))
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		var result Result

		for _, elem := range resTable {
		result.Items = append(result.Items, Item{
			Name:        elem.Name,
			PriceBuying: elem.Price_buy,
		})
		}
		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(result)
		if err != nil {
        	http.Error(w, err.Error(), http.StatusInternalServerError)
    	}
	}
}