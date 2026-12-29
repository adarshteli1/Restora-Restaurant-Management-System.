package store

import (
	"context"
	"database/sql"
	"time"
)

type Menu struct {
	Menu_id    int64      `json:"menu_id"`
	Name       string     `json:"name" validate:"required"`
	Category   string     `json:"category" validate:"required"`
	Start_Date *time.Time `json:"start_date"`
	End_Date   *time.Time `json:"end_date"`
	Created_at time.Time  `json:"created_at"`
	Updated_at time.Time  `json:"updated_at"`
}

type MenuStorage struct {
	db *sql.DB
}

func (s *MenuStorage) CreateMenu(ctx context.Context, menu *Menu) (*Menu, error) {
	query := `
		INSERT INTO menus (name, category, start_date, end_date)
		VALUES ($1, $2, $3, $4)
		RETURNING menu_id, created_at, updated_at;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	err := s.db.QueryRowContext(
		ctx,
		query,
		menu.Name,
		menu.Category,
		menu.Start_Date,
		menu.End_Date,
	).Scan(
		&menu.Menu_id,
		&menu.Created_at,
		&menu.Updated_at,
	)
	if err != nil {
		return nil, err
	}
	return menu, nil

}

func (s *MenuStorage) GetMenuById(ctx context.Context, menuId int64) (*Menu, error) {
	query := `
		SELECT menu_id, name, category, start_date, end_date, created_at, updated_at
 		from menus
		where menu_id=$1
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	var menu Menu
	err := s.db.QueryRowContext(
		ctx,
		query,
		menuId,
	).Scan(
		&menu.Menu_id,
		&menu.Name,
		&menu.Category,
		&menu.Start_Date,
		&menu.End_Date,
		&menu.Created_at,
		&menu.Updated_at,
	)

	if err != nil {
		return nil, err
	}
	return &menu, nil
}

func (s *MenuStorage) GetAllMenus(ctx context.Context) ([]Menu, error) {
	var menu []Menu
	query := `
		SELECT menu_id, name, category, start_date, end_date, created_at, updated_at
		FROM menus
		ORDER BY menu_id ASC;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var m Menu
		err := rows.Scan(&m.Menu_id, &m.Name, &m.Category, &m.Start_Date, &m.End_Date, &m.Created_at, &m.Updated_at)
		if err != nil {
			return nil, err
		}
		menu = append(menu, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return menu, nil
}
func (s *MenuStorage) UpdateMenu(ctx context.Context, name, category string, menuId int64) (*Menu, error) {
	query := `
		UPDATE menus
		SET name=$1 ,category=$2,updated_at=NOW()
		where menu_id=$3
		RETURNING menu_id, name, category, start_date, end_date, created_at, updated_at;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	var menu Menu

	err := s.db.QueryRowContext(
		ctx,
		query,
		name,
		category,
		menuId,
	).Scan(
		&menu.Menu_id,
		&menu.Name,
		&menu.Category,
		&menu.Start_Date,
		&menu.End_Date,
		&menu.Created_at,
		&menu.Updated_at,
	)
	if err != nil {
		return nil, err
	}
	return &menu, nil
}

func (s *MenuStorage) DeleteMenu(ctx context.Context, menuId int64) error {
	query := `
		DELETE FROM menus WHERE menu_id=$1
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	res, err := s.db.ExecContext(ctx, query, menuId)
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
