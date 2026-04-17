package response

const (
	// Валидация
	ErrValidationFailed        = "validation_failed"
	ErrInvalidId               = "invalid_id"
	ErrInvalidEmail            = "invalid_email"
	ErrInvalidDate             = "invalid_date_format"
	ErrPositionAlreadyAssigned = "position_already_assigned"
	ErrParentHasChild          = "parent_already_has_child"
	ErrDecodeFailed            = "decode_failed"

	// Авторизация
	ErrUnauthorized = "unauthorized"
	ErrForbidden    = "forbidden"
	ErrTokenExpired = "token_expired"

	// Ресурсы
	ErrNotFound      = "resource_not_found"
	ErrAlreadyExists = "resource_already_exists"
	ErrConflict      = "resource_conflict"

	// Сервер
	ErrInternal = "internal_error"
	ErrDatabase = "database_error"
	ErrTimeout  = "request_timeout"
)
