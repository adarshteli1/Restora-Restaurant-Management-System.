package main

import (
	"net/http"
)

func (app *application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	data := map[string]string{
		"env":     app.config.env,
		"status":  "ok",
		"version": version,
	}
	// time.Sleep(time.Second * 5)  UNCOMMENT THIS FOR CONCURRENCY CHECK
	if err := writeJSON(w, http.StatusOK, data); err != nil {
		app.internalServerError(w, r, err)
	}

}
