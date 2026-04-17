package domain

type Phone struct {
	ID          int64  `json:"id"`
	EmployeeID  int64  `json:"employee_id"`
	PhoneNumber string `json:"phone_number"`
}
