package employee

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"phone_directory_api/internal/domain"
	"phone_directory_api/internal/dto"
	"phone_directory_api/internal/lib/api/response"
	"phone_directory_api/internal/lib/logger/sl"
	"phone_directory_api/internal/repository"
	"phone_directory_api/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

type EmployeeHandler struct {
	log      *slog.Logger
	svc      *service.EmployeeService
	validate *validator.Validate
}

func NewEmployeeHandler(l *slog.Logger, svc *service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{
		log:      l,
		svc:      svc,
		validate: validator.New(),
	}
}

// CreateEmployee godoc
// @Summary Create new employee
// @Description Creates a new employee record. Requires ADMIN role and valid JWT token.
// @Tags employees
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateEmployeeRequest true "Employee data"
// @Success 201 {object} response.BaseResponse{data=dto.EmployeeResponse} "Employee created successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format or validation failed"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Department not found"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Employee with this email already exists"
// @Failure 422 {object} response.BaseResponse{error=response.ErrorInfo,details=map[string]string} "Validation failed"
// @Router /api/admin/employees [post]
func (h *EmployeeHandler) CreateEmployee(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.employee.CreateEmployee"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	var req dto.CreateEmployeeRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Error("decode failed", sl.Err(err))
		response.Send(w, r, response.Error("decode_failed", "Invalid request format"), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.SendValidationError(w, r, err.(validator.ValidationErrors))
		return
	}

	empl, err := h.svc.Create(r.Context(), req)
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrEmployeeExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrAlreadyExists
		case errors.Is(err, repository.ErrInvalidDepartment):
			statusCode = http.StatusBadRequest
			errorCode = response.ErrValidationFailed
		case errors.Is(err, repository.ErrDepartmentNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("create failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to create employee"), statusCode)
		return
	}

	log.Info("employee created", slog.Int64("id", empl.ID))
	response.SendCreated(w, r, h.toResponse(empl))
}

// GetAllEmployees godoc
// @Summary Get all employees
// @Description Returns list of all employees.
// @Tags employees
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.BaseResponse{data=[]dto.EmployeeResponse} "Employees retrieved successfully"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/employees [get]
func (h *EmployeeHandler) GetAllEmployees(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.employee.GetAllEmployees"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	empls, err := h.svc.GetAll(r.Context())
	if err != nil {
		log.Error("get all failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get employees"), http.StatusInternalServerError)
		return
	}

	result := make([]dto.EmployeeResponse, len(empls))
	for i, e := range empls {
		result[i] = h.toResponse(e)
	}

	log.Info("employees retrieved", slog.Int("count", len(result)))
	response.SendSuccess(w, r, result)
}

// GetEmployee godoc
// @Summary Get employee by ID
// @Description Returns full employee details including department, positions, and phones.
// @Tags employees
// @Produce json
// @Security BearerAuth
// @Param id path int true "Employee ID"
// @Success 200 {object} response.BaseResponse{data=dto.EmployeeResponse} "Employee found"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid employee ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Employee not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/employees/{id} [get]
func (h *EmployeeHandler) GetEmployee(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.employee.GetEmployee"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid employee ID"), http.StatusBadRequest)
		return
	}

	empl, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			response.SendNotFound(w, r, "employee")
			return
		}
		log.Error("get failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get employee"), http.StatusInternalServerError)
		return
	}

	log.Info("employee retrieved", slog.Int64("id", empl.ID))
	response.SendSuccess(w, r, h.toResponse(empl))
}

// GetByDepartment godoc
// @Summary Get employees by department
// @Description Returns list of employees working in specified department.
// @Tags employees
// @Produce json
// @Security BearerAuth
// @Param department_id path int true "Department ID"
// @Success 200 {object} response.BaseResponse{data=[]dto.EmployeeResponse} "Employees retrieved successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid department ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Department not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/departments/{department_id}/employees [get]
func (h *EmployeeHandler) GetByDepartment(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.employee.GetByDepartment"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	deptIDStr := chi.URLParam(r, "department_id")
	deptID, err := strconv.ParseInt(deptIDStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid department ID"), http.StatusBadRequest)
		return
	}

	allEmpls, err := h.svc.GetAll(r.Context())
	if err != nil {
		log.Error("get all failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get employees"), http.StatusInternalServerError)
		return
	}

	var result []dto.EmployeeResponse
	for _, e := range allEmpls {
		if e.DepartmentID != nil && *e.DepartmentID == deptID {
			result = append(result, h.toResponse(e))
		}
	}

	log.Info("department employees retrieved", slog.Int64("department_id", deptID), slog.Int("count", len(result)))
	response.SendSuccess(w, r, result)
}

// UpdateEmployee godoc
// @Summary Update employee
// @Description Partial update of employee fields. Only provided fields will be updated.
// @Tags employees
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Employee ID"
// @Param request body dto.UpdateEmployeeRequest true "Fields to update"
// @Success 200 {object} response.BaseResponse{data=dto.EmployeeResponse} "Employee updated successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format or validation failed"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Employee or department not found"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Email already exists"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/employees/{id} [put]
func (h *EmployeeHandler) UpdateEmployee(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.employee.UpdateEmployee"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid employee ID"), http.StatusBadRequest)
		return
	}

	var req dto.UpdateEmployeeRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		log.Error("decode failed", sl.Err(err))
		response.Send(w, r, response.Error("decode_failed", "Invalid request format"), http.StatusBadRequest)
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
		case errors.Is(err, repository.ErrEmployeeNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		case errors.Is(err, repository.ErrInvalidDepartment):
			statusCode = http.StatusBadRequest
			errorCode = response.ErrValidationFailed
		case errors.Is(err, repository.ErrEmployeeExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrAlreadyExists
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("update failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to update employee"), statusCode)
		return
	}

	log.Info("employee updated", slog.Int64("id", updated.ID))
	response.SendSuccess(w, r, h.toResponse(updated))
}

// DeleteEmployee godoc
// @Summary Delete employee
// @Description Permanently removes employee record.
// @Tags employees
// @Security BearerAuth
// @Param id path int true "Employee ID"
// @Success 204 "Employee deleted successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid employee ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Employee not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/employees/{id} [delete]
func (h *EmployeeHandler) DeleteEmployee(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.employee.DeleteEmployee"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid employee ID"), http.StatusBadRequest)
		return
	}

	err = h.svc.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrEmployeeNotFound) {
			response.SendNotFound(w, r, "employee")
			return
		}
		log.Error("delete failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to delete employee"), http.StatusInternalServerError)
		return
	}

	log.Info("employee deleted", slog.Int64("id", id))
	w.WriteHeader(http.StatusNoContent)
}

// SearchEmployees godoc
// @Summary Search employees
// @Description Search employees by name or email using query parameters.
// @Tags employees
// @Produce json
// @Security BearerAuth
// @Param query query string false "Search query (matches name or email)"
// @Param department_id query int false "Filter by department ID"
// @Success 200 {object} response.BaseResponse{data=[]dto.EmployeeResponse} "Search results"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid query parameters"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/employees/search [get]
func (h *EmployeeHandler) SearchEmployees(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.employee.SearchEmployees"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	query := r.URL.Query().Get("query")
	deptIDStr := r.URL.Query().Get("department_id")

	var deptID *int64
	if deptIDStr != "" {
		id, err := strconv.ParseInt(deptIDStr, 10, 64)
		if err != nil {
			response.Send(w, r, response.Error("invalid_id", "Invalid department ID"), http.StatusBadRequest)
			return
		}
		deptID = &id
	}

	allEmpls, err := h.svc.GetAll(r.Context())
	if err != nil {
		log.Error("get all failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to search employees"), http.StatusInternalServerError)
		return
	}

	var result []dto.EmployeeResponse
	for _, e := range allEmpls {
		if deptID != nil && (e.DepartmentID == nil || *e.DepartmentID != *deptID) {
			continue
		}

		if query != "" {
			q := strings.ToLower(query)
			if !strings.Contains(strings.ToLower(e.FullName), q) &&
				!strings.Contains(strings.ToLower(e.Email), q) {
				continue
			}
		}
		result = append(result, h.toResponse(e))
	}

	log.Info("search completed", slog.String("query", query), slog.Int("results", len(result)))
	response.SendSuccess(w, r, result)
}

func (h *EmployeeHandler) toResponse(empl *domain.Employee) dto.EmployeeResponse {
	positions := make([]int64, len(empl.Positions))
	for i, p := range empl.Positions {
		positions[i] = p.ID
	}

	phones := make([]int64, len(empl.Phones))
	for i, ph := range empl.Phones {
		phones[i] = ph.ID
	}

	return dto.EmployeeResponse{
		ID:           empl.ID,
		DepartmentID: empl.DepartmentID,
		ManagerID:    empl.ManagerID,
		FullName:     empl.FullName,
		Email:        empl.Email,
		Address:      empl.Address,
		Comment:      empl.Comment,
		PositionIDs:  positions,
		PhoneIDs:     phones,
	}
}

func RegisterRoutes(r chi.Router, h *EmployeeHandler) {
	r.Route("/employees", func(r chi.Router) {
		r.Post("/", h.CreateEmployee)
		r.Get("/", h.GetAllEmployees)
		r.Get("/{id}", h.GetEmployee)
		r.Put("/{id}", h.UpdateEmployee)
		r.Delete("/{id}", h.DeleteEmployee)
		r.Get("/search", h.SearchEmployees)
	})

	r.Get("/departments/{department_id}/employees", h.GetByDepartment)
}
