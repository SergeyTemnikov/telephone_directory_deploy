package repository

import (
	"context"
	"errors"
	"fmt"
	"phone_directory_api/internal/model"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.DBUser) (*model.DBUser, error)
	Update(ctx context.Context, user *model.DBUser) error
	Delete(ctx context.Context, id int64) error
	GetAll(ctx context.Context) ([]*model.DBUser, error)
	GetByID(ctx context.Context, id int64) (*model.DBUser, error)
	GetByEmail(ctx context.Context, email string) (*model.DBUser, error)
	GetAllRoles(ctx context.Context) ([]model.DBRole, error)
	GetRoles(ctx context.Context, userID int64) ([]model.DBRole, error)
	AssignRole(ctx context.Context, userID, roleID int64) error
	RemoveRole(ctx context.Context, userID, roleID int64) error
	SetActiveStatus(ctx context.Context, userID int64, active bool) error
	DeactivateExpiredUsers(ctx context.Context, now time.Time) (int64, error)
}

type postgresUserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return &postgresUserRepo{pool: pool}
}

func (r *postgresUserRepo) Create(ctx context.Context, user *model.DBUser) (*model.DBUser, error) {
	query := `
        INSERT INTO users (email, password_hash, end_date_of_access, active_status)
        VALUES ($1, $2, $3, $4)
        RETURNING user_id
    `

	err := r.pool.QueryRow(
		ctx,
		query,
		user.Email,
		user.PasswordHash,
		user.EndDateOfAccess,
		user.ActiveStatus,
	).Scan(&user.UserID)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUserExists
		}
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (r *postgresUserRepo) Update(ctx context.Context, user *model.DBUser) error {
	query := `
        UPDATE users
        SET 
            email = $2,
            password_hash = COALESCE($3, password_hash),
            end_date_of_access = $4,
            active_status = $5
        WHERE user_id = $1
    `

	result, err := r.pool.Exec(
		ctx,
		query,
		user.UserID,
		user.Email,
		user.PasswordHash,
		user.EndDateOfAccess,
		user.ActiveStatus,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrUserExists
		}
		return fmt.Errorf("update user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *postgresUserRepo) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM users WHERE user_id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("cannot delete user with existing relations: %w", err)
		}
		return fmt.Errorf("delete user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *postgresUserRepo) GetAll(ctx context.Context) ([]*model.DBUser, error) {
	query := `
        SELECT user_id, email, password_hash, end_date_of_access, active_status
        FROM users
        ORDER BY email
    `

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	var users []*model.DBUser
	for rows.Next() {
		var u model.DBUser
		if err := rows.Scan(
			&u.UserID,
			&u.Email,
			&u.PasswordHash,
			&u.EndDateOfAccess,
			&u.ActiveStatus,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, &u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}

func (r *postgresUserRepo) GetByID(ctx context.Context, id int64) (*model.DBUser, error) {
	query := `
        SELECT user_id, email, password_hash, end_date_of_access, active_status
        FROM users
        WHERE user_id = $1
    `
	var u model.DBUser
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&u.UserID, &u.Email, &u.PasswordHash, &u.EndDateOfAccess, &u.ActiveStatus,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get user by ID: %w", err)
	}
	return &u, nil
}

func (r *postgresUserRepo) GetByEmail(ctx context.Context, email string) (*model.DBUser, error) {
	query := `
        SELECT user_id, email, password_hash, end_date_of_access, active_status
        FROM users
        WHERE email = $1
    `
	var u model.DBUser
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.UserID, &u.Email, &u.PasswordHash, &u.EndDateOfAccess, &u.ActiveStatus,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return &u, nil
}

func (r *postgresUserRepo) GetAllRoles(ctx context.Context) ([]model.DBRole, error) {
	query := `
        SELECT role_id, name
        FROM roles
        ORDER BY name
    `

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query roles: %w", err)
	}
	defer rows.Close()

	var roles []model.DBRole
	for rows.Next() {
		var role model.DBRole
		if err := rows.Scan(&role.RoleID, &role.Name); err != nil {
			return nil, fmt.Errorf("scan role: %w", err)
		}
		roles = append(roles, role)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate roles: %w", err)
	}

	return roles, nil
}

func (r *postgresUserRepo) GetRoles(ctx context.Context, userID int64) ([]model.DBRole, error) {
	query := `
        SELECT r.role_id, r.name
        FROM roles r
        JOIN user_roles ur ON r.role_id = ur.role_id
        WHERE ur.user_id = $1
    `
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []model.DBRole
	for rows.Next() {
		var role model.DBRole
		if err := rows.Scan(&role.RoleID, &role.Name); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	return roles, rows.Err()
}

func (r *postgresUserRepo) AssignRole(ctx context.Context, userID, roleID int64) error {
	query := `INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)`
	_, err := r.pool.Exec(ctx, query, userID, roleID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrRoleAlreadyAssigned
		}

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrInvalidUserOrRole
		}
		return fmt.Errorf("assign role: %w", err)
	}
	return nil
}

func (r *postgresUserRepo) RemoveRole(ctx context.Context, userID, roleID int64) error {
	query := `
        DELETE FROM user_roles
        WHERE user_id = $1 AND role_id = $2
    `

	result, err := r.pool.Exec(ctx, query, userID, roleID)
	if err != nil {
		return fmt.Errorf("remove role from database: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrRoleNotAssigned
	}

	return nil
}

func (r *postgresUserRepo) SetActiveStatus(ctx context.Context, userID int64, active bool) error {
	query := `UPDATE users SET active_status = $2 WHERE user_id = $1`
	res, err := r.pool.Exec(ctx, query, userID, active)
	if err != nil {
		return fmt.Errorf("set active status: %w", err)
	}
	if res.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *postgresUserRepo) DeactivateExpiredUsers(ctx context.Context, now time.Time) (int64, error) {
	query := `
        UPDATE users
        SET active_status = false
        WHERE active_status = true
          AND end_date_of_access <= $1
        RETURNING user_id, email
    `

	rows, err := r.pool.Query(ctx, query, now)
	if err != nil {
		return 0, fmt.Errorf("deactivate expired users: %w", err)
	}
	defer rows.Close()

	var deactivated []struct {
		UserID int64
		Email  string
	}

	for rows.Next() {
		var item struct {
			UserID int64
			Email  string
		}
		if err := rows.Scan(&item.UserID, &item.Email); err != nil {
			return 0, err
		}
		deactivated = append(deactivated, item)
	}

	return int64(len(deactivated)), rows.Err()
}
