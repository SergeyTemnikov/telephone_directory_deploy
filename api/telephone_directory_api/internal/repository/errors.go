// internal/repository/errors.go
package repository

import "errors"

// Ошибки пользователя
var (
	ErrUserExists          = errors.New("user_already_exists")
	ErrUserNotFound        = errors.New("user_not_found")
	ErrInvalidRole         = errors.New("invalid_role_specified")
	ErrUserRoleExists      = errors.New("user_role_already_exists")
	ErrRoleNotFound        = errors.New("user_role_not_found")
	ErrRoleAlreadyAssigned = errors.New("user_alredy_assigned_this_role")
	ErrRoleNotAssigned     = errors.New("role_not_assigned")
	ErrInvalidUserOrRole   = errors.New("invalid_user_or_role")
)

// Ошибки сотрудника
var (
	ErrEmployeeExists    = errors.New("employee_already_exists")
	ErrEmployeeNotFound  = errors.New("employee_not_found")
	ErrInvalidDepartment = errors.New("invalid_employee_department")
	ErrInvalidManager    = errors.New("invalid_employee_manager")
	ErrInvalidManagerID  = errors.New("invalid_manager_id")
)

// Ошибки позиции сотрудника
var (
	ErrPositionExists    = errors.New("position_already_exists")
	ErrPositionNotFound  = errors.New("position_not_found")
	ErrPositionsNotFound = errors.New("positions_not_found")

	ErrEmployeePositionExists    = errors.New("employee_position_already_exists")
	ErrEmployeePositionNotFound  = errors.New("employee_position_not_found")
	ErrEmployeePositionsNotFound = errors.New("employee_positions_not_found")
)

// Ошибки телефона сотрудника
var (
	ErrPhoneExists     = errors.New("phone_already_exists")
	ErrPhoneNotFound   = errors.New("phone_not_found")
	ErrPhonesNotFound  = errors.New("phones_not_found")
	ErrInvalidEmployee = errors.New("invalid_employee_id")
)

// Ошибки департаментов
var (
	ErrDepartmentExists              = errors.New("department_already_exists")
	ErrDepartmentNotFound            = errors.New("department_not_found")
	ErrDepartmentsNotFound           = errors.New("departments_not_found")
	ErrInvalidParent                 = errors.New("invalid_parent_department")
	ErrDepartmentHasEmployees        = errors.New("department_has_employees")
	ErrDepartmentHasChildren         = errors.New("department_has_children")
	ErrDepartmentHasChild            = errors.New("department_already_has_child")
	ErrDepartmentHasMultipleChildren = errors.New("department_has_multiple_children")
	ErrCircularReference             = errors.New("circular_hierarchy_reference")
)
