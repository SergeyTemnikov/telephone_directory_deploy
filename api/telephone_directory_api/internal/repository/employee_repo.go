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

type EmployeeRepository interface {
	Create(ctx context.Context, empl *model.DBEmployee) (*model.DBEmployee, error)
	GetAll(ctx context.Context) ([]*model.DBEmployee, error)
	GetByID(ctx context.Context, id int64) (*model.DBEmployee, error)
	Update(ctx context.Context, empl *model.DBEmployee) error
	Delete(ctx context.Context, id int64) error
}

type postgresEmployeeRepo struct {
	pool *pgxpool.Pool
}

func NewEmployeeRepository(pool *pgxpool.Pool) EmployeeRepository {
	return &postgresEmployeeRepo{pool: pool}
}

func (r *postgresEmployeeRepo) Create(ctx context.Context, empl *model.DBEmployee) (*model.DBEmployee, error) {
	query := `
		INSERT INTO employees (department_id, manager_id, full_name, email, address, comment)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING employee_id
	`
	err := r.pool.QueryRow(
		ctx,
		query,
		empl.DepartmentID,
		empl.ManagerID,
		empl.FullName,
		empl.Email,
		empl.Address,
		empl.Comment,
	).Scan(&empl.EmployeeID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrEmployeeExists
		}
		return nil, fmt.Errorf("create employee: %w", err)
	}

	return empl, nil
}

func (r *postgresEmployeeRepo) GetAll(ctx context.Context) ([]*model.DBEmployee, error) {
	query := `
        SELECT employee_id, department_id, manager_id, full_name, email, address, comment
        FROM employees
        ORDER BY full_name
    `

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query employees: %w", err)
	}
	defer rows.Close()

	var empls []*model.DBEmployee
	for rows.Next() {
		var e model.DBEmployee
		if err := rows.Scan(
			&e.EmployeeID,
			&e.DepartmentID,
			&e.ManagerID,
			&e.FullName,
			&e.Email,
			&e.Address,
			&e.Comment,
		); err != nil {
			return nil, fmt.Errorf("scan employee: %w", err)
		}
		empls = append(empls, &e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate employees: %w", err)
	}

	return empls, nil
}

func (r *postgresEmployeeRepo) GetByID(ctx context.Context, id int64) (*model.DBEmployee, error) {
	query := `
		SELECT employee_id, department_id, manager_id, full_name, email, address, comment
		FROM employees
		WHERE employee_id = $1
	`

	var empl model.DBEmployee
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&empl.EmployeeID,
		&empl.DepartmentID,
		&empl.ManagerID,
		&empl.FullName,
		&empl.Email,
		&empl.Address,
		&empl.Comment,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEmployeeNotFound
		}
		return nil, fmt.Errorf("get employee: %w", err)
	}

	return &empl, nil
}

func (r *postgresEmployeeRepo) Update(ctx context.Context, empl *model.DBEmployee) error {
	query := `
		UPDATE employees
		SET department_id = $2,
			manager_id = $3,
			full_name =$4,
			email = $5,
			address = $6,
			comment = $7
		WHERE employee_id = $1
	`

	result, err := r.pool.Exec(
		ctx,
		query,
		empl.EmployeeID,
		empl.DepartmentID,
		empl.ManagerID,
		empl.FullName,
		empl.Email,
		empl.Address,
		empl.Comment,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrEmployeeExists
		}
		return fmt.Errorf("update employee: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrEmployeeNotFound
	}

	return nil
}

func (r *postgresEmployeeRepo) Delete(ctx context.Context, id int64) error {
	query := `
		DELETE FROM employees
		WHERE employee_id = $1
	`
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete employee: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrEmployeeNotFound
	}

	return nil
}
