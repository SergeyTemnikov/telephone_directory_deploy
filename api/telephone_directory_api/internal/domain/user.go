package domain

import "time"

type User struct {
	ID              int64     `json:"id"`
	Email           string    `json:"email"`
	EndDateOfAccess time.Time `json:"end_date_of_access"`
	IsActive        bool      `json:"is_active"`
	Roles           []Role    `json:"roles,omitempty"`
}

func (u *User) HasAccess() bool {
	return u.IsActive && time.Now().Before(u.EndDateOfAccess)
}

func (u *User) HasRole(roleName string) bool {
	for _, role := range u.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}
