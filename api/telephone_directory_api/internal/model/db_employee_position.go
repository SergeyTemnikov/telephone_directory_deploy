package model

type DBEmployeePosition struct {
	EmployeePositionID int64 `db:"id"`
	EmployeeID         int64 `db:"employee_id"`
	PositionID         int64 `db:"position_id"`
}
