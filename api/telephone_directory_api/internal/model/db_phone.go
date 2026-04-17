package model

type DBPhone struct {
	EmployeePhoneID int64  `db:"employee_phone_id"`
	EmployeeID      int64  `db:"employee_id"`
	PhoneNumber     string `db:"phone_number"`
}
