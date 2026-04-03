package updaterlastprice

import (
	"log/slog"
	"net/http"
	"steam-db/internal/domain"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"

	resp "steam-db/internal/lib/api/response"
	"steam-db/internal/lib/logger/sl"
)

type Request struct {
	Name string `json:"name" validate:"required"`
	Price_last float64 `json:"price_last" validate:"required"`
}

type Response struct {
	resp.Response
}

type Updater interface {
	UpdateLastSell (rule domain.ByuingRule) (int64, error)
} 

func New(log *slog.Logger, updater Updater) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.get.updaterlastprice.New"

		log = log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		var req Request
		err := render.DecodeJSON(r.Body, &req)
		if err != nil {
			log.Error("failed to decode json", sl.Err(err))

			render.JSON(w, r, resp.Error("failed to decode req"))

			return 
		}

		log.Info("req decode", slog.Any("req", req))

		if err := validator.New().Struct(req); err != nil {
			validateErr := err.(validator.ValidationErrors)

			log.Error("invalid request", sl.Err(err))

			render.JSON(w, r, resp.ValidationError(validateErr))

			return
		}
		id, err := updater.UpdateLastSell(domain.ByuingRule{
			Name: req.Name,
			Price_last: req.Price_last,
		})
		if err != nil {
			log.Error("failed to add transaction", sl.Err(err))

			render.JSON(w, r, resp.Error("failed to add"))

			return 
		}

		log.Info("transaction added", slog.Int64("id",id))

		render.JSON(w, r, Response{
			Response: resp.OK(),
		})
	}	
}