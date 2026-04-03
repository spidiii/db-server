package main

import (
	_ "log"
	"log/slog"
	"net/http"
	"os"
	"steam-db/internal/config"
	_ "steam-db/internal/domain"
	"steam-db/internal/lib/logger/handlers/slogpretty"
	"steam-db/internal/lib/logger/sl"
	"steam-db/internal/storage/sqlite"
	_ "time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	buyingRules "steam-db/internal/storage/buyingRules"
	br_viewer "steam-db/internal/http-server/handlers/buyingRules/viewer"
	br_config "steam-db/internal/http-server/handlers/buyingRules/configsender"
	br_adder "steam-db/internal/http-server/handlers/buyingRules/adder"
	br_updaterlastprice "steam-db/internal/http-server/handlers/buyingRules/updaterlastprice"
	br_updaterbuyprice "steam-db/internal/http-server/handlers/buyingRules/updaterbuyingprice"
	db_adder "steam-db/internal/http-server/handlers/db/add/adder"
	"steam-db/internal/http-server/handlers/db/add/form"
	byname "steam-db/internal/http-server/handlers/db/get/byName"
	getsummary "steam-db/internal/http-server/handlers/db/get/getSummary"
	mwLogger "steam-db/internal/http-server/middleware/logger"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)
	
	log.Info("Starting")

	storage, err := sqlite.New(cfg.StoragePath)
	if err != nil {
		log.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}

	storage_rules, err := buyingRules.New(cfg.StorageBRPath)
	if err != nil {
		log.Error("failed to init storage", sl.Err(err))
		os.Exit(1)
	}

	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(mwLogger.New(log))
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	router.Route("/", func(r chi.Router) {
		r.Use(middleware.BasicAuth("steam-db", map[string]string{
			cfg.HTTPServer.User: cfg.HTTPServer.Password,
		}))

		r.Post("/add", db_adder.New(log, storage))
		r.Get("/summary", getsummary.New(log, storage))
		r.Get("/summary/*", byname.New(log, storage))
		r.Get("/form", form.New(log))
	})

	router.Post("/rule/add", br_adder.New(log, storage_rules))
	router.Get("/rule/all", br_viewer.New(log, storage_rules))
	router.Get("/rule/config", br_config.New(log, storage_rules))
	router.Post("/rule/updatelast", br_updaterlastprice.New(log, storage_rules))
	router.Post("/rule/updatebuy", br_updaterbuyprice.New(log, storage_rules))

	log.Info("starting server", slog.String("address", cfg.Address))

	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  cfg.HTTPServer.Timeout,
		WriteTimeout: cfg.HTTPServer.Timeout,
		IdleTimeout:  cfg.HTTPServer.IdleTimeout,
	}
	if err := srv.ListenAndServe(); err != nil {
			log.Error("failed to start server")
	}


	log.Error("server stopped")
}

func setupLogger(env string) *slog.Logger{
	var log *slog.Logger
	switch env {
	case envLocal:
		log = setupPrettySlog()
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))		
	}
	return log
}


func setupPrettySlog() *slog.Logger {
	opts := slogpretty.PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handler)
}