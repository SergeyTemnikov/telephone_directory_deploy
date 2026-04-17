package auth

import (
	"net/http"
	"phone_directory_api/internal/lib/api/response"
	"phone_directory_api/internal/repository"

	"github.com/go-chi/render"
)

func RequireRoles(userRepo repository.UserRepository, requiredRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserIDFromContext(r.Context())
			if !ok {
				render.JSON(w, r, response.Error("unauthorized", "User not in context"))
				return
			}

			roles, err := userRepo.GetRoles(r.Context(), userID)
			if err != nil {
				render.JSON(w, r, response.Error("forbidden", "Could not load user roles"))
				return
			}

			hasRole := false
			for _, role := range roles {
				for _, required := range requiredRoles {
					if role.Name == required {
						hasRole = true
						break
					}
				}
			}

			if !hasRole {
				render.JSON(w, r, response.Error("forbidden", "Insufficient permissions"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
