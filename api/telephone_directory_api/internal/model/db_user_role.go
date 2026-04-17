package model

type DBUserRole struct {
	UserID int64 `db:"user_id"`
	RoleID int64 `db:"role_id"`
}
