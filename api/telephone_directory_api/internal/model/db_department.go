package model

type DBDepartment struct {
	DepartmentID       int64  `db:"department_id"`
	Name               string `db:"name"`
	ParentDepartmentID *int64 `db:"parent_department_id"`
}
