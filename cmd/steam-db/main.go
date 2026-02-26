package main

import (
	_ "log"
	"log/slog"
	"net/http"
	"os"
	"steam-db/internal/config"
	_ "steam-db/internal/domain"
	"steam-db/internal/lib/logger/sl"
	"steam-db/internal/storage/sqlite"
	_ "time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"steam-db/internal/http-server/handlers/add/adder"
	"steam-db/internal/http-server/handlers/add/form"
	byname "steam-db/internal/http-server/handlers/get/byName"
	getsummary "steam-db/internal/http-server/handlers/get/getSummary"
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
	a, err := storage.GetByName("sad")
	log.Info("asd", "asdd", a, "err", err)
	router := chi.NewRouter()

	router.Use(middleware.RequestID)
	router.Use(mwLogger.New(log))
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	router.Post("/add", adder.New(log, storage))
	router.Get("/summary", getsummary.New(log, storage))
	router.Get("/summary/*", byname.New(log, storage))
	router.Get("/form", form.New(log))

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
	var opts slog.HandlerOptions 

	switch env {
	case envLocal:
		opts.Level = slog.LevelDebug
	case envDev:
		opts.Level = slog.LevelDebug
	case envProd:
		opts.Level = slog.LevelInfo
	default: 
		opts.Level = slog.LevelWarn
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &opts))
}