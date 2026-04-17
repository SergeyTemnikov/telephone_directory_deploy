package repository

import (
	"context"
	"errors"
	"fmt"
	"phone_directory_api/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PhoneRepository interface {
	Create(ctx context.Context, phone *model.DBPhone) (*model.DBPhone, error)
	GetByID(ctx context.Context, id int64) (*model.DBPhone, error)
	GetByEmployeeID(ctx context.Context, emplId int64) ([]*model.DBPhone, error)
	Update(ctx context.Context, phone *model.DBPhone) error
	Delete(ctx context.Context, id int64) error
}

type postgresPhoneRepo struct {
	pool *pgxpool.Pool
}

func NewPhoneRepository(pool *pgxpool.Pool) PhoneRepository {
	return &postgresPhoneRepo{pool: pool}
}

func (r *postgresPhoneRepo) Create(ctx context.Context, phone *model.DBPhone) (*model.DBPhone, error) {
	query := `
		INSERT INTO employee_phones (employee_id, phone_number)
		VALUES ($1, $2)
		RETURNING employee_phone_id
	`

	err := r.pool.QueryRow(ctx, query, phone.EmployeeID, phone.PhoneNumber).
		Scan(&phone.EmployeePhoneID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrPhoneExists
		}
		return nil, fmt.Errorf("create employee phone: %w", err)
	}

	return phone, nil
}

func (r *postgresPhoneRepo) GetByID(ctx context.Context, id int64) (*model.DBPhone, error) {
	query := `
        SELECT employee_phone_id, employee_id, phone_number
        FROM employee_phones
        WHERE employee_phone_id = $1
    `

	var phone model.DBPhone
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&phone.EmployeePhoneID,
		&phone.EmployeeID,
		&phone.PhoneNumber,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPhoneNotFound
		}
		return nil, fmt.Errorf("get phone: %w", err)
	}

	return &phone, nil
}

func (r *postgresPhoneRepo) GetByEmployeeID(ctx context.Context, emplId int64) ([]*model.DBPhone, error) {
	query := `
        SELECT employee_phone_id, employee_id, phone_number
        FROM employee_phones
        WHERE employee_id = $1
        ORDER BY phone_number
    `

	rows, err := r.pool.Query(ctx, query, emplId)
	if err != nil {
		return nil, fmt.Errorf("query employee phones: %w", err)
	}
	defer rows.Close()

	var phones []*model.DBPhone
	for rows.Next() {
		var p model.DBPhone
		if err := rows.Scan(&p.EmployeePhoneID, &p.EmployeeID, &p.PhoneNumber); err != nil {
			return nil, fmt.Errorf("scan phone: %w", err)
		}
		phones = append(phones, &p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate phones: %w", err)
	}

	return phones, nil
}

func (r *postgresPhoneRepo) Update(ctx context.Context, phone *model.DBPhone) error {
	query := `
		UPDATE employee_phones
		SET phone_number = $2
		WHERE employee_phone_id = $1 
	`

	res, err := r.pool.Exec(ctx, query, phone.EmployeePhoneID, phone.PhoneNumber)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrPhoneExists
		}
		return fmt.Errorf("update phone: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrPhoneNotFound
	}

	return nil
}

func (r *postgresPhoneRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.pool.Exec(ctx, `DELETE FROM employee_phones WHERE employee_phone_id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete phone: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrPhoneNotFound
	}

	return nil
}
