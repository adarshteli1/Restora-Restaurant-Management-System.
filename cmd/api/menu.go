package main

import (
	"Restora/internal/store"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
)

type CreateMenuPayload struct {
	Name       string    `json:"name" validate:"required"`
	Category   string    `json:"category" validate:"required"`
	Start_Date time.Time `json:"start_date"`
	End_Date   time.Time `json:"end_date"`
}
type UpdateMenuPayload struct {
	Name     string `json:"name" validate:"required"`
	Category string `json:"category" validate:"required"`
}

func (app *application) createMenuHandler(w http.ResponseWriter, r *http.Request) {
	var payload CreateMenuPayload

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	menu := &store.Menu{
		Name:       payload.Name,
		Category:   payload.Category,
		Start_Date: &payload.Start_Date,
		End_Date:   &payload.End_Date,
	}
	ctx := r.Context()
	menu, err := app.storage.Menu.CreateMenu(ctx, *menu)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusCreated, menu); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) getMenuHandler(w http.ResponseWriter, r *http.Request) {

	menuId, err := getMenuID(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	ctx := r.Context()
	menu, err := app.storage.Menu.GetMenuById(ctx, menuId)
	if err != nil {
		app.notFoundErr(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, menu); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) getAllMenuHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	menu, err := app.storage.Menu.GetAllMenus(ctx)
	if err != nil {
		app.notFoundErr(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, menu); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
func (app *application) updateMenuhandler(w http.ResponseWriter, r *http.Request) {
	var payload UpdateMenuPayload

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	menuId, err := getMenuID(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	ctx := r.Context()
	menu, err := app.storage.Menu.UpdateMenu(ctx, payload.Name, payload.Category, menuId)
	if err != nil {
		app.notFoundErr(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, menu); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
func (app *application) deleteMenuHandler(w http.ResponseWriter, r *http.Request) {
	menuId, err := getMenuID(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	ctx := r.Context()
	if err := app.storage.Menu.DeleteMenu(ctx, menuId); err != nil {
		app.notFoundErr(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, nil); err != nil {
		app.internalServerError(w, r, err)
		return
	}

}

func getMenuID(r *http.Request) (int64, error) {
	menuID, err := strconv.ParseInt(chi.URLParam(r, "menu_id"), 10, 64)
	if err != nil {
		return 0, err
	}

	return menuID, nil
}
