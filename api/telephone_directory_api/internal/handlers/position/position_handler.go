package position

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

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

type PositionHandler struct {
	log      *slog.Logger
	svc      *service.PositionService
	validate *validator.Validate
}

func NewPositionHandler(l *slog.Logger, svc *service.PositionService) *PositionHandler {
	return &PositionHandler{
		log:      l,
		svc:      svc,
		validate: validator.New(),
	}
}

// CreatePosition godoc
// @Summary Create new position
// @Description Creates a new position (job title). Requires ADMIN role and valid JWT token.
// @Tags positions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreatePositionRequest true "Position data"
// @Success 201 {object} response.BaseResponse{data=dto.PositionResponse} "Position created successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format or validation failed"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Position with this name already exists"
// @Failure 422 {object} response.BaseResponse{error=response.ErrorInfo,details=map[string]string} "Validation failed"
// @Router /api/admin/positions [post]
func (h *PositionHandler) CreatePosition(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.position.CreatePosition"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	var req dto.CreatePositionRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Error("decode failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrDecodeFailed, "Invalid request format"), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.SendValidationError(w, r, err.(validator.ValidationErrors))
		return
	}

	pos, err := h.svc.Create(r.Context(), req)
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrPositionExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrAlreadyExists
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("create failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to create position"), statusCode)
		return
	}

	log.Info("position created", slog.Int64("id", pos.ID))
	response.SendCreated(w, r, h.toResponse(pos))
}

// GetAllPositions godoc
// @Summary Get all positions
// @Description Returns list of all available positions.
// @Tags positions
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.BaseResponse{data=[]dto.PositionResponse} "Positions retrieved successfully"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/positions [get]
func (h *PositionHandler) GetAllPositions(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.position.GetAllPositions"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	positions, err := h.svc.GetAll(r.Context())
	if err != nil {
		log.Error("get all failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get positions"), http.StatusInternalServerError)
		return
	}

	result := make([]dto.PositionResponse, len(positions))
	for i, p := range positions {
		result[i] = h.toResponse(p)
	}

	log.Info("positions retrieved", slog.Int("count", len(result)))
	response.SendSuccess(w, r, result)
}

// GetPosition godoc
// @Summary Get position by ID
// @Description Returns position details by ID.
// @Tags positions
// @Produce json
// @Security BearerAuth
// @Param id path int true "Position ID"
// @Success 200 {object} response.BaseResponse{data=dto.PositionResponse} "Position found"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid position ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Position not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/positions/{id} [get]
func (h *PositionHandler) GetPosition(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.position.GetPosition"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid position ID"), http.StatusBadRequest)
		return
	}

	pos, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrPositionNotFound) {
			response.SendNotFound(w, r, "position")
			return
		}
		log.Error("get failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get position"), http.StatusInternalServerError)
		return
	}

	log.Info("position retrieved", slog.Int64("id", pos.ID))
	response.SendSuccess(w, r, h.toResponse(pos))
}

// GetPositionsByEmployee godoc
// @Summary Get positions for employee
// @Description Returns list of positions assigned to a specific employee.
// @Tags positions
// @Produce json
// @Security BearerAuth
// @Param employee_id path int true "Employee ID"
// @Success 200 {object} response.BaseResponse{data=[]dto.PositionResponse} "Positions retrieved successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid employee ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Employee not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/employees/{employee_id}/positions [get]
func (h *PositionHandler) GetPositionsByEmployee(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.position.GetPositionsByEmployee"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	empIDStr := chi.URLParam(r, "employee_id")
	empID, err := strconv.ParseInt(empIDStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid employee ID"), http.StatusBadRequest)
		return
	}

	positions, err := h.svc.GetByEmployeeID(r.Context(), empID)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			response.SendNotFound(w, r, "employee")
			return
		}
		log.Error("get positions failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get positions"), http.StatusInternalServerError)
		return
	}

	result := make([]dto.PositionResponse, len(positions))
	for i, p := range positions {
		result[i] = h.toResponse(p)
	}

	log.Info("employee positions retrieved", slog.Int64("employee_id", empID), slog.Int("count", len(result)))
	response.SendSuccess(w, r, result)
}

// UpdatePosition godoc
// @Summary Update position
// @Description Updates position name. Requires ADMIN role and valid JWT token.
// @Tags positions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Position ID"
// @Param request body dto.UpdatePositionRequest true "New position name"
// @Success 200 {object} response.BaseResponse{data=dto.PositionResponse} "Position updated successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format or validation failed"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Position not found"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Position with this name already exists"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/positions/{id} [put]
func (h *PositionHandler) UpdatePosition(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.position.UpdatePosition"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid position ID"), http.StatusBadRequest)
		return
	}

	var req dto.UpdatePositionRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Error("decode failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrDecodeFailed, "Invalid request format"), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.SendValidationError(w, r, err.(validator.ValidationErrors))
		return
	}

	updated, err := h.svc.Update(r.Context(), id, req)
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrPositionNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		case errors.Is(err, repository.ErrPositionExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrAlreadyExists
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("update failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to update position"), statusCode)
		return
	}

	log.Info("position updated", slog.Int64("id", updated.ID))
	response.SendSuccess(w, r, h.toResponse(updated))
}

// DeletePosition godoc
// @Summary Delete position
// @Description Permanently removes a position. Fails if position is assigned to any employee.
// @Tags positions
// @Security BearerAuth
// @Param id path int true "Position ID"
// @Success 204 "Position deleted successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid position ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Position not found"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Cannot delete: position is assigned to employees"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/positions/{id} [delete]
func (h *PositionHandler) DeletePosition(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.position.DeletePosition"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid position ID"), http.StatusBadRequest)
		return
	}

	err = h.svc.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrPositionNotFound) {
			response.SendNotFound(w, r, "position")
			return
		}

		log.Error("delete failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to delete position"), http.StatusInternalServerError)
		return
	}

	log.Info("position deleted", slog.Int64("id", id))
	w.WriteHeader(http.StatusNoContent)
}

// AssignPositionToEmployee godoc
// @Summary Assign position to employee
// @Description Assigns a position to a specific employee. Requires ADMIN role.
// @Tags positions
// @Security BearerAuth
// @Param employee_id path int true "Employee ID"
// @Param position_id path int true "Position ID"
// @Success 204 "Position assigned successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid employee or position ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Employee or position not found"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Position already assigned to this employee"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/employees/{employee_id}/positions/{position_id} [put]
func (h *PositionHandler) AssignPositionToEmployee(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.position.AssignPositionToEmployee"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	empIDStr := chi.URLParam(r, "employee_id")
	empID, err := strconv.ParseInt(empIDStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid employee ID"), http.StatusBadRequest)
		return
	}

	posIDStr := chi.URLParam(r, "position_id")
	posID, err := strconv.ParseInt(posIDStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid position ID"), http.StatusBadRequest)
		return
	}

	err = h.svc.AddPositionToEmployee(r.Context(), empID, posID)
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrEmployeeNotFound), errors.Is(err, repository.ErrPositionNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		case errors.Is(err, repository.ErrEmployeePositionExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrPositionAlreadyAssigned
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("assign failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to assign position"), statusCode)
		return
	}

	log.Info("position assigned", slog.Int64("employee_id", empID), slog.Int64("position_id", posID))
	w.WriteHeader(http.StatusNoContent)
}

// RemovePositionFromEmployee godoc
// @Summary Remove position from employee
// @Description Removes a position assignment from a specific employee.
// @Tags positions
// @Security BearerAuth
// @Param employee_id path int true "Employee ID"
// @Param position_id path int true "Position ID"
// @Success 204 "Position removed successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid employee or position ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Assignment not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/employees/{employee_id}/positions/{position_id} [delete]
func (h *PositionHandler) RemovePositionFromEmployee(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.position.RemovePositionFromEmployee"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	empIDStr := chi.URLParam(r, "employee_id")
	empID, err := strconv.ParseInt(empIDStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid employee ID"), http.StatusBadRequest)
		return
	}

	posIDStr := chi.URLParam(r, "position_id")
	posID, err := strconv.ParseInt(posIDStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid position ID"), http.StatusBadRequest)
		return
	}

	err = h.svc.RetireEmployeeFromPosition(r.Context(), empID, posID)
	if err != nil {
		if errors.Is(err, repository.ErrPositionNotFound) {
			response.Send(w, r, response.Error("assignment_not_found", "Position not assigned to this employee"), http.StatusNotFound)
			return
		}
		log.Error("remove failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to remove position"), http.StatusInternalServerError)
		return
	}

	log.Info("position removed", slog.Int64("employee_id", empID), slog.Int64("position_id", posID))
	w.WriteHeader(http.StatusNoContent)
}

func (h *PositionHandler) toResponse(pos *domain.Position) dto.PositionResponse {
	return dto.PositionResponse{
		ID:   pos.ID,
		Name: pos.Name,
	}
}

func RegisterRoutes(r chi.Router, h *PositionHandler) {
	r.Route("/positions", func(r chi.Router) {
		r.Post("/", h.CreatePosition)
		r.Get("/", h.GetAllPositions)
		r.Get("/{id}", h.GetPosition)
		r.Put("/{id}", h.UpdatePosition)
		r.Delete("/{id}", h.DeletePosition)
	})

	r.Route("/employees/{employee_id}/positions", func(r chi.Router) {
		r.Get("/", h.GetPositionsByEmployee)
		r.Put("/{position_id}", h.AssignPositionToEmployee)
		r.Delete("/{position_id}", h.RemovePositionFromEmployee)
	})
}
