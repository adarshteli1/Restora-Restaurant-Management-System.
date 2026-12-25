package main

import (
	"Restora/internal/store"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

type application struct {
	config  config
	storage store.Storage
	logger  *zap.SugaredLogger
}

type config struct {
	addr string
	db   dbconfig
	env  string
}
type dbconfig struct {
	addr        string
	maxOpenConn int
	maxIdleConn int
	maxIdleTime string
}

func (app *application) mount() http.Handler {
	router := chi.NewRouter()

	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)
	router.Use(middleware.RequestID)

	router.Route("/v1", func(r chi.Router) {
		r.Get("/health", app.healthCheckHandler)
	})
	return router
}

func (app *application) run(mux http.Handler) error {
	srv := &http.Server{
		Addr:    app.config.addr,
		Handler: mux,
	}
	app.logger.Info("Server has started", zap.String("addr", app.config.addr))
	if err := srv.ListenAndServe(); err != nil {
		return err
	}
	return nil
}
