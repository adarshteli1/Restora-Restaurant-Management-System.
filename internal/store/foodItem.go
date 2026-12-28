package store

import (
	"context"
	"database/sql"
	"time"
)

type FoodItem struct {
	FoodItemID    int64     `json:"food_item_id"`
	FoodItemName  string    `json:"food_item_name"`
	FoodItemPrice float64   `json:"food_item_price"`
	FoodItemImage string    `json:"food_item_image"`
	MenuID        int64     `json:"menu_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type FoodItemStorage struct {
	db *sql.DB
}

func (s *FoodItemStorage) CreateFood(ctx context.Context, foodItem *FoodItem) (*FoodItem, error) {
	query := `
		INSERT INTO foods (food_item_name,food_item_price,food_item_image,menu_id)
		VALUES ($1,$2,$3,$4)
		returning food_item_id,created_at,updated_at;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		foodItem.FoodItemName,
		foodItem.FoodItemPrice,
		foodItem.FoodItemImage,
		foodItem.MenuID,
	).Scan(
		&foodItem.FoodItemID,
		&foodItem.CreatedAt,
		&foodItem.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return foodItem, nil
}

func (s *FoodItemStorage) GetFood(ctx context.Context, FoodId int64) (*FoodItem, error) {
	var FoodItem FoodItem
	query := `
		SELECT food_item_id,food_item_name,food_item_price,food_item_image,menu_id ,created_at,updated_at
		FROM foods
		where food_item_id = $1;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		FoodId,
	).Scan(
		&FoodItem.FoodItemID,
		&FoodItem.FoodItemName,
		&FoodItem.FoodItemPrice,
		&FoodItem.FoodItemImage,
		&FoodItem.MenuID,
		&FoodItem.CreatedAt,
		&FoodItem.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &FoodItem, nil

}

func (s *FoodItemStorage) GetAllFood(ctx context.Context) ([]FoodItem, error) {
	var FoodItems []FoodItem
	query := `
		SELECT food_item_id,food_item_name,food_item_price,food_item_image,menu_id ,created_at,updated_at
		FROM foods
		ORDER BY food_item_id ASC;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var f FoodItem
		if err := rows.Scan(
			&f.FoodItemID,
			&f.FoodItemName,
			&f.FoodItemPrice,
			&f.FoodItemImage,
			&f.MenuID,
			&f.CreatedAt,
			&f.UpdatedAt,
		); err != nil {
			return nil, err
		}
		FoodItems = append(FoodItems, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return FoodItems, nil
}

func (s *FoodItemStorage) UpdateFoodItem(ctx context.Context, FoodItem *FoodItem) (*FoodItem, error) {
	query := `
		update foods 
			set food_item_name=$1,food_item_price=$2,food_item_image=$3,menu_id=$4,
			updated_at = NOW()
		where food_item_id=$5
		returning food_item_id,food_item_name,food_item_price,food_item_image,menu_id,created_at,updated_at;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		FoodItem.FoodItemName,
		FoodItem.FoodItemPrice,
		FoodItem.FoodItemImage,
		FoodItem.MenuID,
		FoodItem.FoodItemID,
	).Scan(
		&FoodItem.FoodItemID,
		&FoodItem.FoodItemName,
		&FoodItem.FoodItemPrice,
		&FoodItem.FoodItemImage,
		&FoodItem.MenuID,
		&FoodItem.CreatedAt,
		&FoodItem.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return FoodItem, nil
}
func (s *FoodItemStorage) DeleteFoodItem(ctx context.Context, FoodId int64) error {
	query := `
	DELETE FROM foods
	WHERE food_item_id = $1;
`

	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, FoodId)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}
