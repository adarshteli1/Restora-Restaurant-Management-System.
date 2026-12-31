package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type OrderItem struct {
	OrderItemId int64     `json:"order_item_id"`
	OrderID     int64     `json:"order_id" validate:"required"`
	FoodItemId  int64     `json:"food_item_id" validate:"required"`
	Quantity    string    `json:"quantity" validate:"required,eq=S|eq=M|eq=L"`
	UnitPrice   float64   `json:"unit_price" validate:"required"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type OrdersItemStorage struct {
	db *sql.DB
}
type AddOrderItemsPayload struct {
	Items []OrderItemPayload `json:"items" validate:"required,min=1,dive"`
}

type OrderItemPayload struct {
	FoodItemID int64  `json:"food_item_id" validate:"required,gt=0"`
	Quantity   string `json:"quantity" validate:"required,oneof=S M L"`
}

func (s *OrdersItemStorage) AddFoodItem(ctx context.Context, tableId int64, AddFood AddOrderItemsPayload) ([]OrderItem, error) {

	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 1. Find the OPEN order for this table.
	var orderID int64

	err = tx.QueryRowContext(ctx, `
			SELECT order_id
			FROM orders
			WHERE table_id = $1
			AND order_status = 'OPEN';
		`, tableId).Scan(&orderID)

	if err != nil {
		return nil, ErrNotFound
	}

	// 2. Insert all food items into that order.
	query := `
			INSERT INTO order_items (
				order_id,
				food_item_id,
				quantity,
				unit_price
			)
			VALUES (
				$1,
				$2,
				$3,
				(SELECT food_item_price
				 FROM foods
				 WHERE food_item_id = $2)
			)
			RETURNING
				order_item_id,
				order_id,
				food_item_id,
				quantity,
				unit_price,
				created_at,
				updated_at;
		`

	var orderItems []OrderItem

	for _, item := range AddFood.Items {
		var orderItem OrderItem

		err := tx.QueryRowContext(
			ctx,
			query,
			orderID,
			item.FoodItemID,
			item.Quantity,
		).Scan(
			&orderItem.OrderItemId,
			&orderItem.OrderID,
			&orderItem.FoodItemId,
			&orderItem.Quantity,
			&orderItem.UnitPrice,
			&orderItem.CreatedAt,
			&orderItem.UpdatedAt,
		)

		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		if err != nil {

			return nil, err
		}

		orderItems = append(orderItems, orderItem)
	}

	// 3. Commit only if every item was inserted successfully.
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return orderItems, nil

}
func (s *OrdersItemStorage) UpdateFoodItem(ctx context.Context, orderItemId, tableId int64, AddFood OrderItemPayload) (*OrderItem, error) {
	var orderItem OrderItem
	query := `
		UPDATE order_items
			SET
				food_item_id = $1,
				quantity = $2,
				unit_price = (
					SELECT food_item_price
					FROM foods
					WHERE food_item_id = $1
				),
				updated_at = NOW()
			WHERE order_id = (
				SELECT order_id
				FROM orders
				WHERE table_id = $3
				AND order_status = 'OPEN'
			)
			AND order_item_id = $4
			RETURNING
				order_item_id,
				order_id,
				food_item_id,
				quantity,
				unit_price,
				created_at,
				updated_at;
	`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		AddFood.FoodItemID,
		AddFood.Quantity,
		tableId,
		orderItemId,
	).Scan(
		&orderItem.OrderItemId,
		&orderItem.OrderID,
		&orderItem.FoodItemId,
		&orderItem.Quantity,
		&orderItem.UnitPrice,
		&orderItem.CreatedAt,
		&orderItem.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &orderItem, nil
}

func (s *OrdersItemStorage) DeleteFoodItem(ctx context.Context, tableId int64, orderId int64) error {
	query := `
		DELETE FROM order_items
        WHERE order_item_id = $1
        AND order_id = (
            SELECT order_id
            FROM orders
            WHERE table_id = $2
            AND order_status = 'OPEN'
        );
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	res, err := s.db.ExecContext(ctx, query, orderId, tableId)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil

}
