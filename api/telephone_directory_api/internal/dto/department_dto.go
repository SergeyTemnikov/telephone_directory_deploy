package dto

type DepartmentDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CreateDepartmentRequest struct {
	Name               string `json:"name" validate:"required,max=50"`
	ParentDepartmentID *int64 `json:"parent_department_id,omitempty" validate:"omitempty,gt=0"`
}

type UpdateDepartmentRequest struct {
	Name               *string `json:"name,omitempty" validate:"omitempty,max=50"`
	ParentDepartmentID *int64  `json:"parent_department_id,omitempty" validate:"omitempty,gt=0"`
}

type DepartmentResponse struct {
	ID     int64          `json:"id"`
	Name   string         `json:"name"`
	Parent *DepartmentDTO `json:"parent,omitempty"`
}
