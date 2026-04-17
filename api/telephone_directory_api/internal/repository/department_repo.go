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

type DepartmentRepository interface {
	Create(ctx context.Context, dept *model.DBDepartment) (*model.DBDepartment, error)
	GetByID(ctx context.Context, id int64) (*model.DBDepartment, error)
	GetChild(ctx context.Context, parentID int64) (*model.DBDepartment, error)
	HasChildren(ctx context.Context, id int64) (bool, error)
	Update(ctx context.Context, dept *model.DBDepartment) error
	Delete(ctx context.Context, id int64) error
	GetAll(ctx context.Context) ([]*model.DBDepartment, error)
}

type postgresDepartmentRepo struct {
	pool *pgxpool.Pool
}

func NewDepartmentRepository(pool *pgxpool.Pool) DepartmentRepository {
	return &postgresDepartmentRepo{pool: pool}
}

func (r *postgresDepartmentRepo) Create(ctx context.Context, dept *model.DBDepartment) (*model.DBDepartment, error) {
	query := `
        INSERT INTO departments (name, parent_department_id)
        VALUES ($1, $2)
        RETURNING department_id
    `

	err := r.pool.QueryRow(ctx, query, dept.Name, dept.ParentDepartmentID).
		Scan(&dept.DepartmentID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDepartmentExists
		}
		return nil, fmt.Errorf("create department: %w", err)
	}

	return dept, nil
}

func (r *postgresDepartmentRepo) GetAll(ctx context.Context) ([]*model.DBDepartment, error) {
	query := `SELECT department_id, name, parent_department_id FROM departments ORDER BY name`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query departments: %w", err)
	}
	defer rows.Close()

	var depts []*model.DBDepartment
	for rows.Next() {
		var d model.DBDepartment
		if err := rows.Scan(&d.DepartmentID, &d.Name, &d.ParentDepartmentID); err != nil {
			return nil, fmt.Errorf("scan department: %w", err)
		}
		depts = append(depts, &d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate departments: %w", err)
	}

	return depts, nil
}

func (r *postgresDepartmentRepo) GetByID(ctx context.Context, id int64) (*model.DBDepartment, error) {
	query := `
        SELECT department_id, name, parent_department_id
        FROM departments
        WHERE department_id = $1
    `

	var dept model.DBDepartment
	err := r.pool.QueryRow(ctx, query, id).
		Scan(&dept.DepartmentID, &dept.Name, &dept.ParentDepartmentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDepartmentNotFound
		}
		return nil, fmt.Errorf("get department: %w", err)
	}

	return &dept, nil
}

func (r *postgresDepartmentRepo) GetChild(ctx context.Context, parentID int64) (*model.DBDepartment, error) {
	query := `
        SELECT department_id, name, parent_department_id
        FROM departments
        WHERE parent_department_id = $1
        LIMIT 2 
    `

	rows, err := r.pool.Query(ctx, query, parentID)
	if err != nil {
		return nil, fmt.Errorf("get child: %w", err)
	}
	defer rows.Close()

	var children []*model.DBDepartment
	for rows.Next() {
		var d model.DBDepartment
		if err := rows.Scan(&d.DepartmentID, &d.Name, &d.ParentDepartmentID); err != nil {
			return nil, err
		}
		children = append(children, &d)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(children) == 0 {
		return nil, pgx.ErrNoRows
	}

	if len(children) > 1 {
		return nil, ErrDepartmentHasMultipleChildren
	}

	return children[0], nil
}

func (r *postgresDepartmentRepo) HasChildren(ctx context.Context, id int64) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM departments WHERE parent_department_id = $1)`
	var exists bool
	err := r.pool.QueryRow(ctx, query, id).Scan(&exists)
	return exists, err
}

func (r *postgresDepartmentRepo) Update(ctx context.Context, dept *model.DBDepartment) error {
	query := `
        UPDATE departments
        SET name = $1, parent_department_id = $2
        WHERE department_id = $3
    `

	result, err := r.pool.Exec(ctx, query, dept.Name, dept.ParentDepartmentID, dept.DepartmentID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDepartmentExists
		}
		return fmt.Errorf("update department: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrDepartmentNotFound
	}

	return nil
}

func (r *postgresDepartmentRepo) Delete(ctx context.Context, id int64) error {
	var empCount int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM employees WHERE department_id = $1`, id).Scan(&empCount)
	if err != nil {
		return fmt.Errorf("check employees: %w", err)
	}
	if empCount > 0 {
		return ErrDepartmentHasEmployees
	}

	hasChildren, err := r.HasChildren(ctx, id)
	if err != nil {
		return err
	}
	if hasChildren {
		return ErrDepartmentHasChildren
	}

	result, err := r.pool.Exec(ctx, `DELETE FROM departments WHERE department_id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete department: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrDepartmentNotFound
	}

	return nil
}
