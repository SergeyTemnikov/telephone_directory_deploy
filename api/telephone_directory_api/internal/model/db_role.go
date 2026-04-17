package model

type DBRole struct {
	RoleID int64  `db:"role_id"`
	Name   string `db:"name"`
}
