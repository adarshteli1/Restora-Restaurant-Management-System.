package store

import (
	"database/sql"
	"time"
)

type FoodItem struct {
	FoodItem_ID    string    `json:"fooditem_id"`
	FoodItem_Name  string    `json:"fooditem_name"`
	FoodItem_Price float64   `json:"fooditem_price"`
	FoodITemImage  string    `json:"fooditem_image"`
	Menu_Id        string    `json:"menu_id"`
	Created_at     time.Time `json:"created_at"`
	Updated_at     time.Time `json:"updated_at"`
}

type FoodItemStorage struct {
	db *sql.DB
}
