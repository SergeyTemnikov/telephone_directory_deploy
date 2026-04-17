package phone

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

type PhoneHandler struct {
	log      *slog.Logger
	svc      *service.PhoneService
	validate *validator.Validate
}

func NewPhoneHandler(l *slog.Logger, svc *service.PhoneService) *PhoneHandler {
	return &PhoneHandler{
		log:      l,
		svc:      svc,
		validate: validator.New(),
	}
}

// CreatePhone godoc
// @Summary Add phone to employee
// @Description Adds a new phone number for an employee. Requires ADMIN role and valid JWT token.
// @Tags phones
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreatePhoneRequest true "Phone data"
// @Success 201 {object} response.BaseResponse{data=dto.PhoneResponse} "Phone added successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format or validation failed"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Employee not found"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Phone number already exists for this employee"
// @Failure 422 {object} response.BaseResponse{error=response.ErrorInfo,details=map[string]string} "Validation failed"
// @Router /api/admin/phones [post]
func (h *PhoneHandler) CreatePhone(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.phone.CreatePhone"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	var req dto.CreatePhoneRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Error("decode failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrDecodeFailed, "Invalid request format"), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.SendValidationError(w, r, err.(validator.ValidationErrors))
		return
	}

	phone, err := h.svc.Create(r.Context(), req)
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrPhoneExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrAlreadyExists
		case errors.Is(err, repository.ErrInvalidEmployee):
			statusCode = http.StatusBadRequest
			errorCode = response.ErrValidationFailed
		case errors.Is(err, repository.ErrEmployeeNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("create failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to add phone"), statusCode)
		return
	}

	log.Info("phone created", slog.Int64("id", phone.ID), slog.Int64("employee_id", phone.EmployeeID))
	response.SendCreated(w, r, h.toResponse(phone))
}

// GetPhone godoc
// @Summary Get phone by ID
// @Description Returns phone details by ID.
// @Tags phones
// @Produce json
// @Security BearerAuth
// @Param id path int true "Phone ID"
// @Success 200 {object} response.BaseResponse{data=dto.PhoneResponse} "Phone found"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid phone ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Phone not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/phones/{id} [get]
func (h *PhoneHandler) GetPhone(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.phone.GetPhone"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid phone ID"), http.StatusBadRequest)
		return
	}

	phone, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrPhoneNotFound) {
			response.SendNotFound(w, r, "phone")
			return
		}
		log.Error("get failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get phone"), http.StatusInternalServerError)
		return
	}

	log.Info("phone retrieved", slog.Int64("id", phone.ID))
	response.SendSuccess(w, r, h.toResponse(phone))
}

// GetPhonesByEmployee godoc
// @Summary Get all phones for employee
// @Description Returns list of all phone numbers assigned to a specific employee.
// @Tags phones
// @Produce json
// @Security BearerAuth
// @Param employee_id path int true "Employee ID"
// @Success 200 {object} response.BaseResponse{data=[]dto.PhoneResponse} "Phones retrieved successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid employee ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Employee not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/employees/{employee_id}/phones [get]
func (h *PhoneHandler) GetPhonesByEmployee(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.phone.GetPhonesByEmployee"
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

	phones, err := h.svc.GetByEmployeeID(r.Context(), empID)
	if err != nil {
		log.Error("get phones failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get phones"), http.StatusInternalServerError)
		return
	}

	result := make([]dto.PhoneResponse, len(phones))
	for i, p := range phones {
		result[i] = h.toResponse(p)
	}

	log.Info("employee phones retrieved", slog.Int64("employee_id", empID), slog.Int("count", len(result)))
	response.SendSuccess(w, r, result)
}

// UpdatePhone godoc
// @Summary Update phone number
// @Description Updates an existing phone number. Requires ADMIN role and valid JWT token.
// @Tags phones
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Phone ID"
// @Param request body dto.UpdatePhoneRequest true "New phone number"
// @Success 200 {object} response.BaseResponse{data=dto.PhoneResponse} "Phone updated successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format or validation failed"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Phone not found"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Phone number already exists"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/phones/{id} [put]
func (h *PhoneHandler) UpdatePhone(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.phone.UpdatePhone"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid phone ID"), http.StatusBadRequest)
		return
	}

	var req dto.UpdatePhoneRequest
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
		case errors.Is(err, repository.ErrPhoneNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		case errors.Is(err, repository.ErrPhoneExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrAlreadyExists
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("update failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to update phone"), statusCode)
		return
	}

	log.Info("phone updated", slog.Int64("id", updated.ID))
	response.SendSuccess(w, r, h.toResponse(updated))
}

// DeletePhone godoc
// @Summary Delete phone
// @Description Permanently removes a phone number.
// @Tags phones
// @Security BearerAuth
// @Param id path int true "Phone ID"
// @Success 204 "Phone deleted successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid phone ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Phone not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/phones/{id} [delete]
func (h *PhoneHandler) DeletePhone(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.phone.DeletePhone"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error(response.ErrInvalidId, "Invalid phone ID"), http.StatusBadRequest)
		return
	}

	err = h.svc.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrPhoneNotFound) {
			response.SendNotFound(w, r, "phone")
			return
		}
		log.Error("delete failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to delete phone"), http.StatusInternalServerError)
		return
	}

	log.Info("phone deleted", slog.Int64("id", id))
	w.WriteHeader(http.StatusNoContent)
}

func (h *PhoneHandler) toResponse(phone *domain.Phone) dto.PhoneResponse {
	return dto.PhoneResponse{
		ID:          phone.ID,
		PhoneNumber: phone.PhoneNumber,
	}
}

func RegisterRoutes(r chi.Router, h *PhoneHandler) {
	r.Route("/phones", func(r chi.Router) {
		r.Post("/", h.CreatePhone)
		r.Get("/{id}", h.GetPhone)
		r.Put("/{id}", h.UpdatePhone)
		r.Delete("/{id}", h.DeletePhone)
	})

	r.Get("/employees/{employee_id}/phones", h.GetPhonesByEmployee)
}
