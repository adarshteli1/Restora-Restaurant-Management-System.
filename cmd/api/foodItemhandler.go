package main

import (
	"Restora/internal/store"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type UpdateFoodItemPayload struct {
	FoodItemName  *string  `json:"food_item_name"`
	FoodItemPrice *float64 `json:"food_item_price" validate:"omitempty,gt=0"`
	FoodItemImage *string  `json:"food_item_image"`
	MenuID        *int64   `json:"menu_id" validate:"omitempty,gt=0"`
}
type CreateFoodItemPayload struct {
	FoodItemName  string  `json:"food_item_name" validate:"required"`
	FoodItemPrice float64 `json:"food_item_price" validate:"required,gt=0"`
	FoodItemImage string  `json:"food_item_image" validate:"required"`
	MenuID        int64   `json:"menu_id" validate:"required,gt=0"`
}

func (app *application) createFoodHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var payload CreateFoodItemPayload

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	food := &store.FoodItem{
		FoodItemName:  payload.FoodItemName,
		FoodItemPrice: payload.FoodItemPrice,
		FoodItemImage: payload.FoodItemImage,
		MenuID:        payload.MenuID,
	}
	fooditem, err := app.storage.FoodItem.CreateFood(ctx, food)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusCreated, fooditem); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
func (app *application) getFoodByIdHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	foodId, err := getFoodID(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	foodItem, err := app.storage.FoodItem.GetFood(ctx, foodId)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, foodItem); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) getAllFoodhandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	menu, err := app.storage.FoodItem.GetAllFood(ctx)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, menu); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
func (app *application) updateFoodHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var payload UpdateFoodItemPayload

	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	//Get Food Form The Db
	foodId, err := getFoodID(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	foodItem, err := app.storage.FoodItem.GetFood(ctx, foodId)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if payload.FoodItemName != nil {
		foodItem.FoodItemName = *payload.FoodItemName
	}
	if payload.FoodItemImage != nil {
		foodItem.FoodItemImage = *payload.FoodItemImage
	}
	if payload.FoodItemPrice != nil {
		foodItem.FoodItemPrice = *payload.FoodItemPrice
	}

	if payload.MenuID != nil {
		foodItem.MenuID = *payload.MenuID
	}

	//Update Food
	updatedfoodItem, err := app.storage.FoodItem.UpdateFoodItem(ctx, foodItem)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, updatedfoodItem); err != nil {
		app.internalServerError(w, r, err)
		return
	}

}
func (app *application) deleteFoodHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	foodId, err := getFoodID(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := app.storage.FoodItem.DeleteFoodItem(ctx, foodId); err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusNoContent, nil); err != nil {
		app.internalServerError(w, r, err)
		return
	}

}

func getFoodID(r *http.Request) (int64, error) {
	menuID, err := strconv.ParseInt(chi.URLParam(r, "food_item_id"), 10, 64)
	if err != nil {
		return 0, err
	}

	return menuID, nil
}
