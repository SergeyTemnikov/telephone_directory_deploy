// internal/middleware/auth/auth.go
package auth

import (
	"context"
	"errors"
	"net/http"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"

	"phone_directory_api/internal/lib/api/response"
	"phone_directory_api/internal/lib/jwt"
	"phone_directory_api/internal/service"
)

type contextKey string

const UserIDKey contextKey = "user_id"

func RequireAuth(authSvc *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenStr, err := jwt.ExtractBearerToken(r.Header.Get("Authorization"))
			if err != nil {
				response.Send(w, r, response.Error("unauthorized", "Missing token"), http.StatusUnauthorized)
				return
			}

			token, err := jwtlib.ParseWithClaims(tokenStr, &jwt.Claims{}, func(token *jwtlib.Token) (interface{}, error) {
				return []byte(authSvc.JwtCfg.SecretKey), nil
			})

			if err != nil {
				statusCode := http.StatusUnauthorized
				errorCode := "invalid_token"

				if errors.Is(err, jwt.ErrTokenExpired) {
					errorCode = "token_expired"
				}

				response.Send(w, r, response.Error(errorCode, "Authentication failed"), statusCode)
				return
			}

			claims, ok := token.Claims.(*jwt.Claims)
			if !ok || !token.Valid {
				response.Send(w, r, response.Error("invalid_token", "Invalid token claims"), http.StatusUnauthorized)
				return
			}

			if !claims.ActiveStatus {
				response.Send(w, r, response.Error("account_disabled", "Account has been disabled"), http.StatusForbidden)
				return
			}

			if time.Now().After(claims.EndDateOfAccess) {
				response.Send(w, r, response.Error("access_expired", "Access period has ended"), http.StatusForbidden)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(UserIDKey).(int64)
	return userID, ok
}
