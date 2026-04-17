package domain

type Employee struct {
	ID           int64      `json:"id"`
	DepartmentID *int64     `json:"department_id,omitempty"`
	ManagerID    *int64     `json:"manager_id,omitempty"`
	FullName     string     `json:"full_name"`
	Email        string     `json:"email"`
	Address      string     `json:"address"`
	Comment      string     `json:"comment,omitempty"`
	Positions    []Position `json:"positions,omitempty"`
	Phones       []Phone    `json:"phones,omitempty"`
}
