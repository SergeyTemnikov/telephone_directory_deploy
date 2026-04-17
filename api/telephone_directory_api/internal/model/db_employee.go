package model

type DBEmployee struct {
	EmployeeID   int64  `db:"employee_id"`
	DepartmentID *int64 `db:"department_id"`
	ManagerID    *int64 `db:"manager_id"`
	FullName     string `db:"full_name"`
	Email        string `db:"email"`
	Address      string `db:"address"`
	Comment      string `db:"comment"`
}
