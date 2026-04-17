package department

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

type DepartmentHandler struct {
	log      *slog.Logger
	svc      *service.DepartmentService
	validate *validator.Validate
}

func NewDepartmentHandler(l *slog.Logger, svc *service.DepartmentService) *DepartmentHandler {
	return &DepartmentHandler{
		log:      l,
		svc:      svc,
		validate: validator.New(),
	}
}

// CreateDepartment godoc
// @Summary Create new department
// @Tags departments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateDepartmentRequest true "Department data"
// @Success 201 {object} response.BaseResponse{data=dto.DepartmentResponse} "Department created successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format or malformed JSON"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing, expired or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions (ADMIN role required)"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Department with this name already exists (code: resource_already_exists)"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Parent department already has a child (code: parent_already_has_child)"
// @Failure 422 {object} response.BaseResponse{error=response.ErrorInfo,details=map[string]string} "Validation failed"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/departments [post]
func (h *DepartmentHandler) CreateDepartment(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.department.Create"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	var req dto.CreateDepartmentRequest
	if err := render.DecodeJSON(r.Body, &req); err != nil {
		response.Send(w, r, response.Error("decode_failed", "Invalid request"), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		response.SendValidationError(w, r, err.(validator.ValidationErrors))
		return
	}

	dept, err := h.svc.Create(r.Context(), req)
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrDepartmentExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrAlreadyExists
		case errors.Is(err, repository.ErrInvalidParent):
			statusCode = http.StatusBadRequest
			errorCode = response.ErrValidationFailed
		case errors.Is(err, repository.ErrDepartmentHasChild):
			statusCode = http.StatusConflict
			errorCode = response.ErrParentHasChild
		case errors.Is(err, repository.ErrCircularReference):
			statusCode = http.StatusBadRequest
			errorCode = response.ErrValidationFailed
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("create failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to create department"), statusCode)
		return
	}

	log.Info("department created", slog.Int64("id", dept.ID))
	response.SendCreated(w, r, h.toResponse(dept))
}

// GetAllDepartments godoc
// @Summary Get all departments
// @Tags departments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.BaseResponse{data=[]dto.DepartmentResponse} "Departments get successfully"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing, expired or invalid JWT token"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Departaments not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/departments/ [get]
func (h *DepartmentHandler) GetAllDepartments(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.department.Create"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	depts, err := h.svc.GetAll(r.Context())
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrDepartmentsNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("get failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to get departments"), statusCode)
		return
	}

	log.Info("departments goted", slog.Int("count", len(depts)))
	response.SendSuccess(w, r, h.toResponseList(depts))
}

// GetDepartment godoc
// @Summary Get department by ID
// @Description Returns department details with parent information.
// @Tags departments
// @Produce json
// @Security BearerAuth
// @Param id path int true "Department ID"
// @Success 200 {object} response.BaseResponse{data=dto.DepartmentResponse} "Department found"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid department ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Department not found"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/departments/{id} [get]
func (h *DepartmentHandler) GetDepartment(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.department.GetDepartment"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid department ID"), http.StatusBadRequest)
		return
	}

	dept, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrDepartmentNotFound) {
			response.SendNotFound(w, r, "department")
			return
		}
		log.Error("get failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get department"), http.StatusInternalServerError)
		return
	}

	log.Info("department retrieved", slog.Int64("id", dept.ID))
	response.SendSuccess(w, r, h.toResponse(dept))
}

// UpdateDepartment godoc
// @Summary Update department
// @Description Partial update of department fields. Only provided fields will be updated.
// @Tags departments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Department ID"
// @Param request body dto.UpdateDepartmentRequest true "Fields to update"
// @Success 200 {object} response.BaseResponse{data=dto.DepartmentResponse} "Department updated successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid request format or validation failed"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Department or parent not found"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Name conflict or parent already has child"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/departments/{id} [put]
func (h *DepartmentHandler) UpdateDepartment(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.department.UpdateDepartment"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid department ID"), http.StatusBadRequest)
		return
	}

	var req dto.UpdateDepartmentRequest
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
		case errors.Is(err, repository.ErrDepartmentNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		case errors.Is(err, repository.ErrInvalidParent):
			statusCode = http.StatusBadRequest
			errorCode = response.ErrValidationFailed
		case errors.Is(err, repository.ErrDepartmentHasChild):
			statusCode = http.StatusConflict
			errorCode = response.ErrParentHasChild
		case errors.Is(err, repository.ErrCircularReference):
			statusCode = http.StatusBadRequest
			errorCode = response.ErrValidationFailed
		case errors.Is(err, repository.ErrDepartmentExists):
			statusCode = http.StatusConflict
			errorCode = response.ErrAlreadyExists
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("update failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to update department"), statusCode)
		return
	}

	log.Info("department updated", slog.Int64("id", updated.ID))
	response.SendSuccess(w, r, h.toResponse(updated))
}

// DeleteDepartment godoc
// @Summary Delete department
// @Description Deletes a department only if it has no employees and no children.
// @Tags departments
// @Security BearerAuth
// @Param id path int true "Department ID"
// @Success 204 "Department deleted successfully"
// @Failure 400 {object} response.BaseResponse{error=response.ErrorInfo} "Invalid department ID"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 404 {object} response.BaseResponse{error=response.ErrorInfo} "Department not found"
// @Failure 409 {object} response.BaseResponse{error=response.ErrorInfo} "Cannot delete: has employees or children"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/admin/departments/{id} [delete]
func (h *DepartmentHandler) DeleteDepartment(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.department.DeleteDepartment"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Send(w, r, response.Error("invalid_id", "Invalid department ID"), http.StatusBadRequest)
		return
	}

	err = h.svc.Delete(r.Context(), id)
	if err != nil {
		var statusCode int
		var errorCode string

		switch {
		case errors.Is(err, repository.ErrDepartmentNotFound):
			statusCode = http.StatusNotFound
			errorCode = response.ErrNotFound
		case errors.Is(err, repository.ErrDepartmentHasEmployees):
			statusCode = http.StatusConflict
			errorCode = "department_has_employees"
		case errors.Is(err, repository.ErrDepartmentHasChildren):
			statusCode = http.StatusConflict
			errorCode = "department_has_children"
		default:
			statusCode = http.StatusInternalServerError
			errorCode = response.ErrInternal
		}

		log.Error("delete failed", sl.Err(err), slog.String("error_code", errorCode))
		response.Send(w, r, response.Error(errorCode, "Failed to delete department"), statusCode)
		return
	}

	log.Info("department deleted", slog.Int64("id", id))
	w.WriteHeader(http.StatusNoContent)
}

func (h *DepartmentHandler) toResponse(dept *domain.Department) dto.DepartmentResponse {
	if dept == nil {
		return dto.DepartmentResponse{}
	}

	var parentDTO *dto.DepartmentDTO
	if dept.Parent != nil && dept.Parent.ID > 0 {
		parentDTO = &dto.DepartmentDTO{
			ID:   dept.Parent.ID,
			Name: dept.Parent.Name,
		}
	}

	return dto.DepartmentResponse{
		ID:     dept.ID,
		Name:   dept.Name,
		Parent: parentDTO,
	}
}

func (h *DepartmentHandler) toResponseList(depts []*domain.Department) []dto.DepartmentResponse {
	result := make([]dto.DepartmentResponse, 0, len(depts))
	for _, d := range depts {
		if d != nil {
			result = append(result, h.toResponse(d))
		}
	}
	return result
}

func RegisterRoutes(r chi.Router, h *DepartmentHandler) {
	r.Route("/departments", func(r chi.Router) {
		r.Post("/", h.CreateDepartment)
		r.Get("/", h.GetAllDepartments)
		r.Get("/{id}", h.GetDepartment)
		r.Put("/{id}", h.UpdateDepartment)
		r.Delete("/{id}", h.DeleteDepartment)
	})
}
