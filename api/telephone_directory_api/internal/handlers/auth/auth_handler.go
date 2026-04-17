package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"phone_directory_api/internal/dto"
	"phone_directory_api/internal/lib/api/response"
	"phone_directory_api/internal/lib/jwt"
	"phone_directory_api/internal/lib/logger/sl"
	"phone_directory_api/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	log      *slog.Logger
	svc      *service.AuthService
	validate *validator.Validate
}

func NewAuthHandler(l *slog.Logger, svc *service.AuthService) *AuthHandler {
	return &AuthHandler{
		log:      l,
		svc:      svc,
		validate: validator.New(),
	}
}

// Login godoc
// @Summary User login
// @Description Authenticate user and receive JWT tokens. No authentication required.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Credentials"
// @Success 200 {object} response.BaseResponse{data=dto.LoginResponse} "Tokens generated successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid credentials or account disabled"
// @Failure 422 {object} response.BaseResponse{error=response.ErrorInfo,details=map[string]string} "Validation failed"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.auth.Login"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	var req dto.LoginRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Error("decode failed", sl.Err(err))
		response.Send(w, r, response.Error("decode_failed", "Invalid request"), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.SendValidationError(w, r, err.(validator.ValidationErrors))
		return
	}

	tokens, err := h.svc.Login(r.Context(), dto.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		log.Warn("login failed", slog.String("email", req.Email), sl.Err(err))

		statusCode := http.StatusUnauthorized
		errorCode := "invalid_credentials"
		if err.Error() == "account_disabled" {
			errorCode = "account_disabled"
		}

		response.Send(w, r, response.Error(errorCode, "Authentication failed"), statusCode)
		return
	}

	log.Info("user logged in", slog.String("email", req.Email))
	response.Send(w, r, response.Success(tokens), http.StatusOK)
}

// Refresh godoc
// @Summary Refresh JWT tokens
// @Description Exchange a valid refresh token for a new access/refresh token pair. No BearerAuth header required (token is in request body).
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshRequest true "Refresh token" example({"refresh_token":"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."})
// @Success 200 {object} response.BaseResponse{data=dto.LoginResponse} "New token pair generated successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format or missing refresh_token"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid, expired or revoked refresh token"
// @Failure 422 {object} response.BaseResponse{error=response.ErrorInfo,details=map[string]string} "Validation failed"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.auth.Refresh"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)
	var req dto.RefreshRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Error("decode failed", sl.Err(err))
		response.Send(w, r, response.Error("decode_failed", "Invalid request format"), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		log.Warn("validation failed", sl.Err(err))
		response.SendValidationError(w, r, err.(validator.ValidationErrors))
		return
	}

	tokens, err := h.svc.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		log.Warn("token refresh failed", sl.Err(err))

		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			statusCode = http.StatusUnauthorized
			errorCode = "token_expired"
		case errors.Is(err, jwt.ErrTokenInvalid), errors.Is(err, jwt.ErrTokenMalformed):
			statusCode = http.StatusUnauthorized
			errorCode = "invalid_token"
		default:
			statusCode = http.StatusInternalServerError
			errorCode = "internal_error"
		}

		response.Send(w, r, response.Error(errorCode, "Failed to refresh token "), statusCode)
		return
	}

	log.Info("tokens refreshed successfully")
	response.Send(w, r, response.Success(tokens), http.StatusOK)
}

func RegisterRoutes(r chi.Router, h *AuthHandler) {
	r.Post("/auth/login", h.Login)
	r.Post("/auth/refresh", h.Refresh)
}
