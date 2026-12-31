package main

import (
	"Restora/internal/store"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (app *application) createOrderHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tableId, err := app.getTableId(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	order, err := app.storage.Orders.CreateOrder(ctx, tableId)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusCreated, order); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) getOrderHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orderId, err := app.getOrderId(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}

	order, err := app.storage.Orders.GetOrder(ctx, orderId)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusCreated, order); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
func (app *application) addOrderItemHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var payload store.AddOrderItemsPayload
	tableId, err := app.getTableId(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	order, err := app.storage.OrderItem.AddFoodItem(ctx, tableId, payload)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusCreated, order); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
func (app *application) updateOrderItemHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("UPDATE HANDLER v2")
	var payload store.OrderItemPayload
	ctx := r.Context()
	orderItemId, err := strconv.ParseInt(chi.URLParam(r, "order_item_id"), 10, 64)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	tableId, err := app.getTableId(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := readJSON(w, r, &payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := validate.Struct(&payload); err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	log.Printf("tableID=%d, orderItemID=%d", tableId, orderItemId)
	order, err := app.storage.OrderItem.UpdateFoodItem(ctx, orderItemId, tableId, payload)
	if err != nil {
		app.internalServerError(w, r, err)
		return
	}
	if err := jsonResponse(w, http.StatusOK, order); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}
func (app *application) deleteOrderItemHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tableId, err := app.getTableId(r)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	orderItemId, err := strconv.ParseInt(chi.URLParam(r, "order_item_id"), 10, 64)
	if err != nil {
		app.badRequestErr(w, r, err)
		return
	}
	if err := app.storage.OrderItem.DeleteFoodItem(ctx, tableId, orderItemId); err != nil {
		app.internalServerError(w, r, err)
		return
	}
}

func (app *application) getOrderId(r *http.Request) (int64, error) {
	orderID, err := strconv.ParseInt(chi.URLParam(r, "order_id"), 10, 64)
	if err != nil {
		return 0, err
	}

	return orderID, nil
}
