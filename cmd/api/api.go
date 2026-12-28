package main

import (
	"Restora/internal/auth"
	"Restora/internal/store"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

type application struct {
	config  config
	storage store.Storage
	logger  *zap.SugaredLogger
	auth    *auth.JWTAuthenticator
}
type authconfig struct {
	token tokenConfig
}
type tokenConfig struct {
	secret string
	exp    time.Duration
	iss    string
	aud    string
}

type config struct {
	addr string
	db   dbconfig
	env  string
	auth authconfig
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
		//healthcheck
		r.Get("/health", app.healthCheckHandler)

		//users
		r.Route("/users", func(r chi.Router) {
			r.Post("/register", app.registerUserHandler)
			r.Post("/login", app.loginUserHandler)
			r.Group(func(r chi.Router) {
				r.Use(app.AuthTokenMiddleware)
				r.Get("/me", app.getUserhandler)
			})

		})

		//menu
		r.Route("/menu", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)
			r.Post("/create", app.createMenuHandler)
			r.Get("/{menu_id}", app.getMenuHandler)
			r.Patch("/{menu_id}", app.CheckOwnership("staff", app.updateMenuhandler))
			r.Delete("/{menu_id}", app.CheckOwnership("admin", app.deleteMenuHandler))
			r.Get("/all", app.CheckOwnership("admin", app.getAllMenuHandler))

		})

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
