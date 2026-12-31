package store

import (
	"context"
	"database/sql"
	"time"
)

type Orders struct {
	OrderID     int64     `json:"order_id"`
	TableID     int64     `json:"table_id"`
	OrderStatus string    `json:"order_status"`
	OrderDate   time.Time `json:"order_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type OrdersStorage struct {
	db *sql.DB
}

type CreateOrderPayload struct {
	TableID int64 `json:"table_id" validate:"required,gt=0"`
}

func (s *OrdersStorage) CreateOrder(ctx context.Context, tableId int64) (*Orders, error) {
	var order Orders
	query := `
		insert into orders(table_id)
  		values ($1)
		returning order_id,table_id,order_status,order_date,created_at,updated_at
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		tableId,
	).Scan(
		&order.OrderID,
		&order.TableID,
		&order.OrderStatus,
		&order.OrderDate,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &order, nil
}
func (s *OrdersStorage) GetOrder(ctx context.Context, tableId int64) (*Orders, error) {
	var order Orders

	query := `
		select order_id,table_id,order_status,order_date,created_at,updated_at 
		from orders where 
		table_id=$1
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		tableId,
	).Scan(
		&order.OrderID,
		&order.TableID,
		&order.OrderStatus,
		&order.OrderDate,
		&order.CreatedAt,
		&order.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &order, nil
}
