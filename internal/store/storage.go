package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var (
	ErrNotFound          = errors.New("resouce not found")
	ErrConflictFollow    = errors.New("resource already exits")
	ErrUserNotActive     = errors.New("user account is not activated")
	ErrEditConflict      = errors.New("edit conflict")
	ErrDuplicateEmail    = errors.New("email already exists")
	ErrTableUnavailable  = errors.New("Table already Occupied")
	ErrDuplicateUsername = errors.New("username already exists")
	QueryTimeOutDuration = time.Second * 5
)

type Storage struct {
	Users interface {
		CreateUser(context.Context, *User) error
		GetUserByEmail(context.Context, string) (*User, error)
		GetUserById(context.Context, int64) (*User, error)
	}
	Menu interface {
		CreateMenu(context.Context, *Menu) (*Menu, error)
		GetAllMenus(context.Context) ([]Menu, error)
		GetMenuById(context.Context, int64) (*Menu, error)
		UpdateMenu(context.Context, string, string, int64) (*Menu, error)
		DeleteMenu(context.Context, int64) error
	}
	Roles interface {
		GetRoleByName(context.Context, string) (*Roles, error)
		GetRoleByID(context.Context, int64) (*Roles, error)
	}
	FoodItem interface {
		CreateFood(context.Context, *FoodItem) (*FoodItem, error)
		GetFood(context.Context, int64) (*FoodItem, error)
		GetAllFood(context.Context) ([]FoodItem, error)
		UpdateFoodItem(context.Context, *FoodItem) (*FoodItem, error)
		DeleteFoodItem(context.Context, int64) error
	}
	Table interface {
		CreateTable(context.Context, *Table) (*Table, error)
		GetTableById(context.Context, int64) (*Table, error)
		GetAllTables(context.Context) (*[]Table, error)
		UpdateTable(context.Context, *Table) (*Table, error)
		BookTable(context.Context, int64) (*Table, error)
		DeleteTable(context.Context, int64) error
	}
	Orders interface {
		CreateOrder(context.Context, int64) (*Orders, error)
		GetOrder(context.Context, int64) (*Orders, error)
	}
	OrderItem interface {
		AddFoodItem(context.Context, int64, AddOrderItemsPayload) ([]OrderItem, error)
		UpdateFoodItem(context.Context, int64, int64, OrderItemPayload) (*OrderItem, error)
		DeleteFoodItem(context.Context, int64, int64) error
	}
}

func NewPostgresStorage(db *sql.DB) Storage {
	return Storage{
		Users:     &UserStorage{db},
		Roles:     &RolesStorage{db},
		Menu:      &MenuStorage{db},
		FoodItem:  &FoodItemStorage{db},
		Table:     &TableStorage{db},
		Orders:    &OrdersStorage{db},
		OrderItem: &OrdersItemStorage{db},
	}
}
