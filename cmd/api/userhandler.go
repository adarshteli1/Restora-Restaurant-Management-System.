package main

import (
	auth "Restora/internal/auth"
	"Restora/internal/store"
	"net/http"
)

type SignupPayLoad struct {
	FirstName string `json:"first_name" validate:"required,min=2,max=50"`
	LastName  string `json:"last_name" validate:"required,min=2,max=50"`
	Email     string `json:"email" validate:"email,required"`
	Password  string `json:"password" validate:"required,min=2,max=50"`
}

type LoginPayload struct {
	Email    string `json:"email" validate:"email,required"`
	Password string `json:"password" validate:"required,min=2,max=50"`
}

func (app *application) registerUserHandler(w http.ResponseWriter, r *http.Request) {
	var payload SignupPayLoad

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	user := &store.User{
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Email:     payload.Email,
	}
	hashedpassword, err := auth.HashPassword(payload.Password)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	user.PasswordHash = hashedpassword
	ctx := r.Context()
	if err := app.storage.Users.CreateUser(ctx, user); err != nil {
		app.internalServerError(w, r, err)
		return
	}

	token, err := app.auth.GenerateToken(user)
	if err != nil {
		app.unAuthorizedErr(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusCreated, token); err != nil {
		app.internalServerError(w, r, err)
		return
	}

}
func (app *application) loginUserHandler(w http.ResponseWriter, r *http.Request) {
	var payload LoginPayload

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	ctx := r.Context()

	user, err := app.storage.Users.GetUserByEmail(ctx, payload.Email)
	if err != nil {
		app.notFoundErr(w, r, err)
		return
	}
	if err := auth.ValidatePassword(payload.Password, user.PasswordHash); err != nil {
		app.unAuthorizedErr(w, r, err)
		return
	}
	token, err := app.auth.GenerateToken(user)
	if err != nil {
		app.unAuthorizedErr(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, token); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) getUserHandler(w http.ResponseWriter, r *http.Request) {
	user, _ := r.Context().Value(userCtx).(*store.User)
	if err := jsonResponse(w, http.StatusFound, user); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
