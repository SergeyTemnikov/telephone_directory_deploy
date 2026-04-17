package domain

type Role struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

const (
	RoleUser  = "USER"
	RoleAdmin = "ADMIN"
)
