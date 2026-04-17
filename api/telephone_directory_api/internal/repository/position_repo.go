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

type PositionRepository interface {
	Create(ctx context.Context, pos *model.DBPosition) (*model.DBPosition, error)
	GetAll(ctx context.Context) ([]*model.DBPosition, error)
	GetByID(ctx context.Context, id int64) (*model.DBPosition, error)
	GetByEmployeeID(ctx context.Context, id int64) ([]*model.DBPosition, error)
	Update(ctx context.Context, pos *model.DBPosition) error
	Delete(ctx context.Context, id int64) error
	AddPositionToEmployee(ctx context.Context, emplId int64, posId int64) (*model.DBEmployeePosition, error)
	RetireEmployeeFromPosition(ctx context.Context, emplId int64, posId int64) error
}

type postgresPositionRepo struct {
	pool *pgxpool.Pool
}

func NewPositionRepository(pool *pgxpool.Pool) PositionRepository {
	return &postgresPositionRepo{pool: pool}
}

func (r *postgresPositionRepo) Create(ctx context.Context, pos *model.DBPosition) (*model.DBPosition, error) {
	query := `
		INSERT INTO positions (name)
		VALUES ($1)
		RETURNING position_id
	`

	err := r.pool.QueryRow(ctx, query, pos.Name).Scan(&pos.PositionID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrPositionExists
		}
		return nil, fmt.Errorf("create position: %w", err)
	}

	return pos, err
}

func (r *postgresPositionRepo) GetAll(ctx context.Context) ([]*model.DBPosition, error) {
	query := `SELECT position_id, name FROM positions ORDER BY name`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query positions: %w", err)
	}
	defer rows.Close()

	var positions []*model.DBPosition
	for rows.Next() {
		var p model.DBPosition
		if err := rows.Scan(&p.PositionID, &p.Name); err != nil {
			return nil, fmt.Errorf("scan position: %w", err)
		}
		positions = append(positions, &p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate positions: %w", err)
	}

	return positions, nil
}

func (r *postgresPositionRepo) GetByID(ctx context.Context, id int64) (*model.DBPosition, error) {
	query := `
		SELECT position_id, name
		FROM positions
		WHERE position_id = $1
	`

	var pos model.DBPosition
	err := r.pool.QueryRow(ctx, query, id).Scan(&pos.PositionID, &pos.Name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPositionNotFound
		}
		return nil, fmt.Errorf("get position: %w", err)
	}

	return &pos, nil
}

func (r *postgresPositionRepo) GetByEmployeeID(ctx context.Context, employeeID int64) ([]*model.DBPosition, error) {
	query := `
        SELECT p.position_id, p.name
        FROM positions p
        INNER JOIN employee_positions ep ON p.position_id = ep.position_id
        WHERE ep.employee_id = $1
        ORDER BY p.name
    `

	rows, err := r.pool.Query(ctx, query, employeeID)
	if err != nil {
		return nil, fmt.Errorf("query employee positions: %w", err)
	}
	defer rows.Close()

	var positions []*model.DBPosition

	for rows.Next() {
		var pos model.DBPosition
		if err := rows.Scan(&pos.PositionID, &pos.Name); err != nil {
			return nil, fmt.Errorf("scan position: %w", err)
		}
		positions = append(positions, &pos)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate positions: %w", err)
	}

	return positions, nil
}

func (r *postgresPositionRepo) Update(ctx context.Context, pos *model.DBPosition) error {
	query := `
		UPDATE positions
		SET name = $2
		WHERE position_id = $1
	`
	res, err := r.pool.Exec(ctx, query, pos.PositionID, pos.Name)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrPositionExists
		}
		return fmt.Errorf("update position: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrPositionNotFound
	}

	return nil
}

func (r *postgresPositionRepo) Delete(ctx context.Context, id int64) error {
	res, err := r.pool.Exec(ctx, `DELETE FROM positions WHERE position_id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete position: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrPositionNotFound
	}

	return nil
}

func (r *postgresPositionRepo) AddPositionToEmployee(ctx context.Context, emplId int64, posId int64) (*model.DBEmployeePosition, error) {
	query := `
		INSERT INTO employee_positions (employee_id, position_id)
		VALUES ($1, $2)
		RETURNING employee_position_id
	`

	var emplPosId int64

	err := r.pool.QueryRow(ctx, query, emplId, posId).Scan(&emplPosId)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrEmployeePositionExists
		}
		return nil, fmt.Errorf("create employee position: %w", err)
	}

	return &model.DBEmployeePosition{
		EmployeePositionID: emplPosId,
		EmployeeID:         emplId,
		PositionID:         posId,
	}, nil
}

func (r *postgresPositionRepo) RetireEmployeeFromPosition(ctx context.Context, emplId int64, posId int64) error {
	query := `
		DELETE FROM employee_positions
		WHERE employee_id = $1 AND position_id = $2
	`
	res, err := r.pool.Exec(ctx, query, emplId, posId)
	if err != nil {
		return fmt.Errorf("delete employee: %w", err)
	}

	if res.RowsAffected() == 0 {
		return ErrEmployeePositionNotFound
	}

	return nil
}
