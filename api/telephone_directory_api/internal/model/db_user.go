package model

import "time"

type DBUser struct {
	UserID          int64     `db:"user_id"`
	Email           string    `db:"email"`
	PasswordHash    *string   `db:"password_hash"`
	EndDateOfAccess time.Time `db:"end_date_of_access"`
	ActiveStatus    bool      `db:"active_status"`
}
