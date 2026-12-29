package store

import (
	"context"
	"database/sql"
	"errors"
)

type Table struct {
	TableID       int64 `json:"table_id"`
	GuestsLimit   int64 `json:"guests_limit"`
	TableOcuupied bool  `json:"table_occupied"`
}

type TableStorage struct {
	db *sql.DB
}

func (s *TableStorage) CreateTable(ctx context.Context, table *Table) (*Table, error) {
	query := `
		insert into tables(guests_limit)
		values ($1)
		returning table_id,guests_limit,table_occupied;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	err := s.db.QueryRowContext(
		ctx,
		query,
		table.GuestsLimit,
	).Scan(
		&table.TableID,
		&table.GuestsLimit,
		&table.TableOcuupied,
	)
	if err != nil {
		return nil, err
	}
	return table, nil
}

func (s *TableStorage) GetTableById(ctx context.Context, tableId int64) (*Table, error) {
	var table Table
	query := `
		select table_id,guests_limit,table_occupied
		from tables
		where table_id=$1
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	err := s.db.QueryRowContext(
		ctx,
		query,
		tableId,
	).Scan(
		&table.TableID,
		&table.GuestsLimit,
		&table.TableOcuupied,
	)
	if err != nil {
		return nil, err
	}
	return &table, nil

}
func (s *TableStorage) GetAllTables(ctx context.Context) (*[]Table, error) {
	var table []Table
	query := `
		select table_id,guests_limit,table_occupied
		from tables
		ORDER BY table_id ASC;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var t Table
		err := rows.Scan(&t.TableID, &t.GuestsLimit, &t.TableOcuupied)
		if err != nil {
			return nil, err
		}
		table = append(table, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &table, nil
}
func (s *TableStorage) UpdateTable(ctx context.Context, table *Table) (*Table, error) {
	query := `
	update tables
	set guests_limit=$1 where table_id=$2
	returning table_id,guests_limit,table_occupied;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	err := s.db.QueryRowContext(
		ctx,
		query,
		table.GuestsLimit,
		table.TableID,
	).Scan(
		&table.TableID,
		&table.GuestsLimit,
		&table.TableOcuupied,
	)
	if err != nil {
		return nil, err
	}
	return table, nil
}
func (s *TableStorage) BookTable(ctx context.Context, tableID int64) (*Table, error) {
	var table Table
	query := `
		update tables
		set table_occupied=true where table_id=$1 AND table_occupied = false
		returning table_id,guests_limit,table_occupied;
	`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()
	err := s.db.QueryRowContext(
		ctx,
		query,
		tableID,
	).Scan(
		&table.TableID,
		&table.GuestsLimit,
		&table.TableOcuupied,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTableUnavailable
		}
		return nil, err
	}
	return &table, nil

}
func (s *TableStorage) DeleteTable(ctx context.Context, tableID int64) error {
	query := `
	delete from tables where table_id=$1
`
	ctx, cancel := context.WithTimeout(ctx, QueryTimeOutDuration)
	defer cancel()

	res, err := s.db.ExecContext(ctx, query, tableID)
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
