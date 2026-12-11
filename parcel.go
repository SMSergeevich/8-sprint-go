package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec(
		`INSERT INTO parcel (client, status, address, created_at) VALUES (?, ?, ?, ?)`,
		p.Client, p.Status, p.Address, p.CreatedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("insert parcel: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("last insert id: %w", err)
	}

	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	var p Parcel
	err := s.db.QueryRow(
		`SELECT number, client, status, address, created_at FROM parcel WHERE number = ?`,
		number,
	).Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)

	return p, err
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	rows, err := s.db.Query(
		`SELECT number, client, status, address, created_at FROM parcel WHERE client = ? ORDER BY number`,
		client,
	)
	if err != nil {
		return nil, fmt.Errorf("select parcels: %w", err)
	}
	defer rows.Close()

	var res []Parcel
	for rows.Next() {
		var p Parcel
		if err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan parcel: %w", err)
		}
		res = append(res, p)
	}

	return res, rows.Err()
}

func (s ParcelStore) SetStatus(number int, status string) error {
	res, err := s.db.Exec(
		`UPDATE parcel SET status = ? WHERE number = ?`,
		status, number,
	)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// SetAddress меняет адрес только у посылки в статусе "registered".
// Для прочих статусов — no-op (без ошибки).
func (s ParcelStore) SetAddress(number int, address string) error {
	_, err := s.db.Exec(
		`UPDATE parcel SET address = ? WHERE number = ? AND status = ?`,
		address, number, ParcelStatusRegistered,
	)
	return err
}

// Delete удаляет только посылку в статусе "registered".
// Для прочих статусов — no-op (без ошибки).
func (s ParcelStore) Delete(number int) error {
	_, err := s.db.Exec(
		`DELETE FROM parcel WHERE number = ? AND status = ?`,
		number, ParcelStatusRegistered,
	)
	return err
}
