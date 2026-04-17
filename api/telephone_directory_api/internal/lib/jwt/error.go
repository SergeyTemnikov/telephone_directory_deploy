package jwt

import "errors"

var (
	// Ошибки токена
	ErrTokenExpired   = errors.New("token_expired")
	ErrTokenInvalid   = errors.New("invalid_token")
	ErrTokenMissing   = errors.New("missing_token")
	ErrTokenMalformed = errors.New("malformed_token")

	// Ошибки конфигурации
	ErrSecretKeyMissing = errors.New("jwt_secret_key_not_configured")
)
