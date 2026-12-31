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
				r.Get("/me", app.getUserHandler)
			})

		})

		//menu
		r.Route("/menu", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)
			r.Post("/create", app.CheckOwnership("manager", app.createMenuHandler))
			r.Get("/{menu_id}", app.getMenuHandler)
			r.Get("/all", app.CheckOwnership("staff", app.getAllMenuHandler))
			r.Patch("/{menu_id}", app.CheckOwnership("manager", app.updateMenuHandler))
			r.Delete("/{menu_id}", app.CheckOwnership("admin", app.deleteMenuHandler))

		})

		// food
		r.Route("/food", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)
			r.Post("/create", app.CheckOwnership("manager", app.createFoodHandler))
			r.Get("/{food_item_id}", app.getFoodByIdHandler)
			r.Get("/all", app.CheckOwnership("staff", app.getAllFoodhandler))
			r.Patch("/update/{food_item_id}", app.CheckOwnership("manager", app.updateFoodHandler))
			r.Delete("/delete/{food_item_id}", app.CheckOwnership("admin", app.deleteFoodHandler))
		})

		//tables
		r.Route("/table", func(r chi.Router) {
			r.Use(app.AuthTokenMiddleware)
			r.Post("/create", app.CheckOwnership("manager", app.createtableHandler))
			r.Get("/all", app.CheckOwnership("staff", app.getAlltablehandler))
			r.Patch("/update/{table_id}", app.CheckOwnership("manager", app.updatetableHandler))
			r.Get("/book/{table_id}", app.CheckOwnership("staff", app.booktableHandler))
			r.Delete("/delete/{table_id}", app.CheckOwnership("admin", app.deletetableHandler))

			//orders
			r.Route("/{table_id}", func(r chi.Router) {
				r.Get("/", app.gettableByIdHandler)
				r.Post("/create", app.createOrderHandler)
				r.Get("/{order_id}", app.getOrderHandler)
				r.Route("/order_item", func(r chi.Router) {
					r.Post("/", app.addOrderItemHandler)
					r.Patch("/{order_item_id}", app.updateOrderItemHandler)
					r.Delete("/{order_item_id}", app.deleteOrderItemHandler)
				})
			})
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
