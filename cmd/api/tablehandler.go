package main

import (
	"Restora/internal/store"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Tablepayload struct {
	GuestsLimit int64 `json:"guests_limit"`
}

func (app *application) createtableHandler(w http.ResponseWriter, r *http.Request) {
	var payload Tablepayload
	ctx := r.Context()
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	table := &store.Table{
		GuestsLimit: payload.GuestsLimit,
	}
	table, err := app.storage.Table.CreateTable(ctx, table)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusCreated, table); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
func (app *application) gettableByIdHandler(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()
	tableId, err := app.getTableId(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	table, err := app.storage.Table.GetTableById(ctx, tableId)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, table); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
func (app *application) getAlltablehandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	table, err := app.storage.Table.GetAllTables(ctx)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, table); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
func (app *application) updatetableHandler(w http.ResponseWriter, r *http.Request) {
	var payload Tablepayload
	ctx := r.Context()

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	tableId, err := app.getTableId(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	table := &store.Table{
		TableID:     tableId,
		GuestsLimit: payload.GuestsLimit,
	}
	t, err := app.storage.Table.UpdateTable(ctx, table)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, t); err != nil {
		app.internalServerError(w, r, err)
		return
	}

}
func (app *application) booktableHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tableId, err := app.getTableId(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	table, err := app.storage.Table.BookTable(ctx, tableId)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusCreated, table); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) deletetableHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tableId, err := app.getTableId(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := app.storage.Table.DeleteTable(ctx, tableId); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusNoContent, nil); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) getTableId(r *http.Request) (int64, error) {
	tableId, err := strconv.ParseInt(chi.URLParam(r, "table_id"), 10, 64)
	if err != nil {
		return 0, err
	}

	return tableId, nil
}
