package main

import (
	"Restora/internal/auth"
	"Restora/internal/database"
	"Restora/internal/env"
	"Restora/internal/store"
	"time"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

const version = "0.0.1"

func main() {

	//load the Env
	_ = godotenv.Load()

	//config

	cfg := config{
		addr: env.GetString("ADDR", ":8000"),
		db: dbconfig{
			addr:        env.GetString("DB_ADDR", "postgres://admin:admin123@localhost:5432/restora?sslmode=disable"),
			maxOpenConn: env.GetInt("DB_MAX_OPEN_CONNECTIONS", 2),
			maxIdleConn: env.GetInt("DB_MAX_IDLE_CONNECTIONS", 2),
			maxIdleTime: env.GetString("DB_IDLE_TIME", "2m"),
		},
		env: env.GetString("env", "development"),
		auth: authconfig{
			token: tokenConfig{
				secret: env.GetString("JWT_SECRET_KEY", "example"),
				exp:    time.Hour * 24, //1 Day
				iss:    "Social",
				aud:    "Social",
			},
		},
	}
	//logger
	logger := zap.Must(zap.NewProduction()).Sugar()
	defer logger.Sync()

	//storage
	db, err := database.New(
		cfg.db.addr,
		cfg.db.maxOpenConn,
		cfg.db.maxIdleConn,
		cfg.db.maxIdleTime,
	)
	if err != nil {
		logger.Panic(err)
	}

	store := store.NewPostgresStorage(db)

	//auth
	auth := auth.NewJWTAuthenticator(cfg.auth.token.secret, cfg.auth.token.iss, cfg.auth.token.aud, cfg.auth.token.exp)
	app := &application{
		config:  cfg,
		storage: store,
		logger:  logger,
		auth:    auth,
	}
	mux := app.mount()
	logger.Fatal(app.run(mux))
}
