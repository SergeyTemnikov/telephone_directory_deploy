package user

import (
	"errors"
	"log/slog"
	"net/http"
	"phone_directory_api/internal/domain"
	"phone_directory_api/internal/dto"
	"phone_directory_api/internal/lib/api/response"
	"phone_directory_api/internal/lib/logger/sl"
	"phone_directory_api/internal/repository"
	"phone_directory_api/internal/service"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

type UserHandler struct {
	log      *slog.Logger
	svc      *service.UserService
	validate *validator.Validate
}

func NewUserHandler(l *slog.Logger, s *service.UserService) *UserHandler {
	h := &UserHandler{
		log:      l,
		svc:      s,
		validate: validator.New(),
	}
	h.validate.RegisterValidation("date_format", func(fl validator.FieldLevel) bool {
		_, err := time.Parse("2006-01-02", fl.Field().String())
		return err == nil
	})

	return h
}

// CreateUser godoc
// @Summary Create new user
// @Description Creates a new user account. Requires ADMIN role and valid JWT token.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateUserRequest true "User data"
// @Success 201 {object} response.BaseResponse{data=dto.UserResponse} "User created successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "User with this email already exists"
// @Failure 422 {object} response.BaseResponse{error=response.ErrorInfo,details=map[string]string} "Validation failed"
// @Router /api/admin/users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.admin.user.CreateUser"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	var req dto.CreateUserRequest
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

	user, err := h.svc.Create(r.Context(), req)
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrUserExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrAlreadyExists
		case errors.Is(err, repository.ErrInvalidRole):
			statusCode = http.StatusBadRequest
			errorCode = response.ErrValidationFailed
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("create failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to create user"), statusCode)
		return
	}

	log.Info("user created", slog.Int64("user_id", user.ID))
	response.SendCreated(w, r, h.toResponse(user))
}

// GetAllUsers godoc
// @Summary Get all users
// @Description Returns list of all user accounts. Requires ADMIN role and valid JWT token.
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.BaseResponse{data=[]dto.UserResponse} "Users retrieved successfully"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/users [get]
func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.admin.user.GetAllUsers"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	users, err := h.svc.GetAll(r.Context())
	if err != nil {
		log.Error("get all failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get users"), http.StatusInternalServerError)
		return
	}

	userDTOs := make([]dto.UserResponse, len(users))
	for i, u := range users {
		userDTOs[i] = h.toResponse(u)
	}

	log.Info("users retrieved", slog.Int("count", len(userDTOs)))
	response.SendSuccess(w, r, userDTOs)
}

// GetUserByID godoc
// @Summary Get user by ID
// @Tags users
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} response.BaseResponse{data=dto.UserResponse}
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo}
// @Router /api/admin/users/{id} [get]
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.admin.user.GetUserByID"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid user ID"), http.StatusBadRequest)
		return
	}

	user, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			response.SendNotFound(w, r, "user")
			return
		}
		log.Error("get failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get user"), http.StatusInternalServerError)
		return
	}

	response.SendSuccess(w, r, h.toResponse(user))
}

// UpdateUser godoc
// @Summary Update user
// @Description Partial update of user fields. Requires ADMIN role. Password field is optional; if provided, must be at least 8 characters.
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Param request body dto.UpdateUserRequest true "Fields to update"
// @Success 200 {object} response.BaseResponse{data=dto.UserResponse}
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 422 {object} response.BaseResponse{error=response.ErrorInfo,details=map[string]string} "Validation failed"
// @Router /api/admin/users/{id} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.admin.user.UpdateUser"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid user ID"), http.StatusBadRequest)
		return
	}

	var req dto.UpdateUserRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		response.Send(w, r, response.Error("decode_failed", "Invalid request"), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.SendValidationError(w, r, err.(validator.ValidationErrors))
		return
	}

	user, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrUserNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		case errors.Is(err, repository.ErrUserExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrAlreadyExists
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("update failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to update user"), statusCode)
		return
	}

	log.Info("user updated", slog.Int64("user_id", user.ID))
	response.SendSuccess(w, r, h.toResponse(user))
}

// DeleteUser godoc
// @Summary Delete user
// @Tags users
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 204 "User deleted successfully"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo}
// @Router /api/admin/users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.admin.user.DeleteUser"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid user ID"), http.StatusBadRequest)
		return
	}

	err = h.svc.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			response.SendNotFound(w, r, "user")
			return
		}
		log.Error("delete failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to delete user"), http.StatusInternalServerError)
		return
	}

	log.Info("user deleted", slog.Int64("user_id", id))
	w.WriteHeader(http.StatusNoContent)
}

// AssignUserRole godoc
// @Summary Assign role to user
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id path int true "User ID"
// @Param request body dto.AssignRoleRequest true "Role assignment"
// @Success 204 "Role assigned successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo}
// @Router /api/admin/users/{user_id}/roles [post]
func (h *UserHandler) AssignUserRole(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.admin.user.AssignUserRole"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	userIDStr := chi.URLParam(r, "user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid user ID"), http.StatusBadRequest)
		return
	}

	var req dto.AssignRoleRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		response.Send(w, r, response.Error("decode_failed", "Invalid request"), http.StatusBadRequest)
		return
	}

	req.UserId = userID

	if err := h.validate.Struct(req); err != nil {
		response.SendValidationError(w, r, err.(validator.ValidationErrors))
		return
	}

	err = h.svc.AssignRole(r.Context(), req)
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrRoleAlreadyAssigned):
			statusCode = http.StatusConflict
			errorCode = "role_already_assigned"
		case errors.Is(err, repository.ErrInvalidUserOrRole):
			statusCode = http.StatusBadRequest
			errorCode = response.ErrValidationFailed
		case errors.Is(err, repository.ErrUserNotFound), errors.Is(err, repository.ErrRoleNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("assign role failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to assign role"), statusCode)
		return
	}

	log.Info("role assigned", slog.Int64("user_id", userID), slog.Int64("role_id", req.RoleId))
	w.WriteHeader(http.StatusNoContent)
}

// RemoveUserRole godoc
// @Summary Remove role from user
// @Tags users
// @Security BearerAuth
// @Param user_id path int true "User ID"
// @Param role_id path int true "Role ID"
// @Success 204 "Role removed successfully"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo}
// @Router /api/admin/users/{user_id}/roles/{role_id} [delete]
func (h *UserHandler) RemoveUserRole(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.admin.user.RemoveUserRole"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	userID, err := strconv.ParseInt(chi.URLParam(r, "user_id"), 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid user ID"), http.StatusBadRequest)
		return
	}

	roleID, err := strconv.ParseInt(chi.URLParam(r, "role_id"), 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid role ID"), http.StatusBadRequest)
		return
	}

	err = h.svc.RemoveRole(r.Context(), userID, roleID)
	if err != nil {
		if errors.Is(err, repository.ErrRoleNotAssigned) {
			response.Send(w, r, response.Error("role_not_assigned", "Role not assigned to user"), http.StatusNotFound)
			return
		}
		log.Error("remove role failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to remove role"), http.StatusInternalServerError)
		return
	}

	log.Info("role removed", slog.Int64("user_id", userID), slog.Int64("role_id", roleID))
	w.WriteHeader(http.StatusNoContent)
}

// ToggleActiveStatus godoc
// @Summary Enable/disable user account
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Param request body dto.ToggleStatusRequest true "New status"
// @Success 200 {object} response.BaseResponse{data=dto.UserResponse}
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo}
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo}
// @Router /api/admin/users/{id}/status [patch]
func (h *UserHandler) ToggleActiveStatus(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.admin.user.ToggleActiveStatus"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid user ID"), http.StatusBadRequest)
		return
	}

	var req dto.ToggleStatusRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		response.Send(w, r, response.Error("decode_failed", "Invalid request"), http.StatusBadRequest)
		return
	}

	err = h.svc.SetActiveStatus(r.Context(), id, req.Active)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			response.SendNotFound(w, r, "user")
			return
		}
		log.Error("toggle status failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to update status"), http.StatusInternalServerError)
		return
	}

	user, _ := h.svc.GetByID(r.Context(), id)
	if user != nil {
		response.SendSuccess(w, r, h.toResponse(user))
	} else {
		w.WriteHeader(http.StatusNoContent)
	}
}

// GetAllRoles godoc
// @Summary Get all available roles
// @Description Returns list of all roles that can be assigned to users. Requires ADMIN role and valid JWT token.
// @Tags users
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.BaseResponse{data=[]dto.RoleDTO} "Roles retrieved successfully"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/users/roles [get]
func (h *UserHandler) GetAllRoles(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.admin.user.GetAllRoles"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	roles, err := h.svc.GetAllRoles(r.Context())
	if err != nil {
		log.Error("get roles failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get roles"), http.StatusInternalServerError)
		return
	}

	roleDTOs := make([]dto.RoleDTO, len(roles))
	for i, role := range roles {
		roleDTOs[i] = dto.RoleDTO{
			ID:   role.ID,
			Name: role.Name,
		}
	}

	log.Info("roles retrieved", slog.Int("count", len(roleDTOs)))
	response.SendSuccess(w, r, roleDTOs)
}

func (h *UserHandler) toResponse(user *domain.User) dto.UserResponse {
	roles := make([]dto.RoleDTO, len(user.Roles))
	for i, r := range user.Roles {
		roles[i] = dto.RoleDTO{ID: r.ID, Name: r.Name}
	}

	return dto.UserResponse{
		ID:              user.ID,
		Email:           user.Email,
		EndDateOfAccess: user.EndDateOfAccess,
		IsActive:        user.IsActive,
		Roles:           roles,
	}
}

func RegisterRoutes(r chi.Router, h *UserHandler) {
	r.Route("/users", func(r chi.Router) {
		r.Get("/", h.GetAllUsers)
		r.Post("/", h.CreateUser)
		r.Get("/{id}", h.GetUserByID)
		r.Put("/{id}", h.UpdateUser)
		r.Delete("/{id}", h.DeleteUser)
		r.Patch("/{id}/status", h.ToggleActiveStatus)

		r.Get("/roles", h.GetAllRoles)
		r.Post("/{user_id}/roles", h.AssignUserRole)
		r.Delete("/{user_id}/roles/{role_id}", h.RemoveUserRole)
	})
}
