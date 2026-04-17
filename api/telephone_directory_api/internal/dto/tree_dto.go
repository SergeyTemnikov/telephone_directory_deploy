package dto

type OrganizationTreeResponse struct {
	Meta        OrganizationMeta    `json:"meta"`
	Departments []DepartmentFlatDTO `json:"departments"`
	Employees   []EmployeeFullDTO   `json:"employees"`
}

type OrganizationMeta struct {
	RootDepartmentID int64  `json:"root_department_id"`
	TotalDepartments int    `json:"total_departments"`
	TotalEmployees   int    `json:"total_employees"`
	GeneratedAt      string `json:"generated_at"`
}

type DepartmentFlatDTO struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	ParentDepartmentID *int64 `json:"parent_department_id,omitempty"`
	Level              int    `json:"level"`
}

type EmployeeFullDTO struct {
	ID           int64         `json:"id"`
	DepartmentID *int64        `json:"department_id,omitempty"`
	ManagerID    *int64        `json:"manager_id,omitempty"`
	FullName     string        `json:"full_name"`
	Email        string        `json:"email"`
	Address      string        `json:"address"`
	Comment      string        `json:"comment,omitempty"`
	Positions    []PositionDTO `json:"positions"`
	Phones       []PhoneDTO    `json:"phones"`
}
