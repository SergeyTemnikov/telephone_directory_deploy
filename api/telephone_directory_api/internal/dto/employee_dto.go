package dto

type CreateEmployeeRequest struct {
	DepartmentID *int64   `json:"department_id"`
	ManagerID    *int64   `json:"manager_id"`
	FullName     string   `json:"full_name" validate:"required,min=2,max=100"`
	Email        string   `json:"email" validate:"required,email"`
	Address      string   `json:"address" validate:"required,min=5,max=100"`
	Comment      string   `json:"comment,omitempty"`
	PositionIDs  []int64  `json:"position_ids,omitempty"`
	Phones       []string `json:"phones,omitempty"`
}

type UpdateEmployeeRequest struct {
	DepartmentID *int64  `json:"department_id,omitempty" validate:"omitempty,gt=0"`
	ManagerID    *int64  `json:"manager_id,omitempty" validate:"omitempty"`
	FullName     *string `json:"full_name,omitempty" validate:"omitempty,min=2,max=100"`
	Email        *string `json:"email,omitempty" validate:"omitempty,email"`
	Address      *string `json:"address,omitempty" validate:"omitempty,min=5,max=100"`
	Comment      *string `json:"comment,omitempty" validate:"omitempty,max=150"`
}

type EmployeeResponse struct {
	ID           int64   `json:"id"`
	DepartmentID *int64  `json:"department_id,omitempty"`
	ManagerID    *int64  `json:"manager_id,omitempty"`
	FullName     string  `json:"full_name"`
	Email        string  `json:"email"`
	Address      string  `json:"address"`
	Comment      string  `json:"comment,omitempty"`
	PositionIDs  []int64 `json:"position_ids"`
	PhoneIDs     []int64 `json:"phone_ids"`
}

type PositionDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CreatePositionRequest struct {
	Name string `json:"name" validate:"required"`
}

type UpdatePositionRequest struct {
	Name *string `json:"name" validate:"required"`
}

type PositionResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type PhoneDTO struct {
	ID          int64  `json:"id"`
	PhoneNumber string `json:"phone_number"`
}

type CreatePhoneRequest struct {
	EmployeeID  int64  `json:"employee_id" validate:"required,gt=0"`
	PhoneNumber string `json:"phone_number" validate:"required,min=3,max=20"`
}

type UpdatePhoneRequest struct {
	PhoneNumber *string `json:"phone_number" validate:"required,min=3,max=20"`
}

type PhoneResponse struct {
	ID          int64  `json:"id"`
	PhoneNumber string `json:"phone_number"`
}
