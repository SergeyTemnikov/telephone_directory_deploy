package jwt

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID          int64     `json:"user_id"`
	ActiveStatus    bool      `json:"active_status"`
	EndDateOfAccess time.Time `json:"end_date"`
	Roles           []string  `json:"roles"`
	jwt.RegisteredClaims
}

type Config struct {
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	SecretKey       string
}

func (cfg *Config) Validate() error {
	if cfg.SecretKey == "" {
		return ErrSecretKeyMissing
	}
	if len(cfg.SecretKey) < 32 {
		return fmt.Errorf("secret key too short: minimum 32 characters required")
	}
	if cfg.AccessTokenTTL <= 0 {
		return fmt.Errorf("access_token_ttl must be positive")
	}
	if cfg.RefreshTokenTTL <= 0 {
		return fmt.Errorf("refresh_token_ttl must be positive")
	}
	return nil
}

type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	TokenType    string    `json:"token_type"`
}

func GenerateTokens(cfg Config, userID int64, activeStatus bool, endDate time.Time, roles []string) (*TokenPair, error) {
	if err := (&cfg).Validate(); err != nil {
		return nil, fmt.Errorf("invalid jwt config: %w", err)
	}

	now := time.Now()

	accessClaims := Claims{
		UserID:          userID,
		ActiveStatus:    activeStatus,
		EndDateOfAccess: endDate,
		Roles:           roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(cfg.AccessTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Subject:   fmt.Sprintf("user:%d", userID),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessStr, err := accessToken.SignedString([]byte(cfg.SecretKey))
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	refreshClaims := Claims{
		UserID:          userID,
		ActiveStatus:    activeStatus,
		EndDateOfAccess: endDate,
		Roles:           roles,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(cfg.RefreshTokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Subject:   fmt.Sprintf("refresh:%d", userID),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshStr, err := refreshToken.SignedString([]byte(cfg.SecretKey))
	if err != nil {
		return nil, fmt.Errorf("sign refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessStr,
		RefreshToken: refreshStr,
		ExpiresAt:    now.Add(cfg.AccessTokenTTL),
		TokenType:    "Bearer",
	}, nil
}

func VerifyAccessToken(cfg Config, tokenStr string) (int64, error) {
	if tokenStr == "" {
		return 0, ErrTokenMissing
	}

	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(cfg.SecretKey), nil
	})

	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return 0, ErrTokenExpired
		case errors.Is(err, jwt.ErrTokenMalformed):
			return 0, ErrTokenMalformed
		case errors.Is(err, jwt.ErrTokenSignatureInvalid):
			return 0, ErrTokenInvalid
		case errors.Is(err, jwt.ErrTokenNotValidYet):
			return 0, ErrTokenInvalid
		case errors.Is(err, jwt.ErrTokenUnverifiable):
			return 0, ErrTokenInvalid
		default:
			return 0, ErrTokenInvalid
		}
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims.UserID, nil
	}

	return 0, ErrTokenInvalid
}

func VerifyRefreshToken(cfg Config, tokenStr string) (int64, error) {
	return VerifyAccessToken(cfg, tokenStr)
}

func ExtractBearerToken(header string) (string, error) {
	if header == "" {
		return "", ErrTokenMissing
	}

	const prefix = "Bearer "

	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", ErrTokenMalformed
	}

	token := strings.TrimSpace(header[len(prefix):])
	if token == "" {
		return "", ErrTokenMissing
	}

	return token, nil
}

func GetUserIDFromClaims(token *jwt.Token) (int64, error) {
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims.UserID, nil
	}
	return 0, ErrTokenInvalid
}
