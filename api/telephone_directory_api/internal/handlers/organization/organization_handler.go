package organization

import (
	"log/slog"
	"net/http"
	"phone_directory_api/internal/lib/api/response"
	"phone_directory_api/internal/lib/logger/sl"
	"phone_directory_api/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type OrganizationHandler struct {
	log *slog.Logger
	svc *service.OrganizationService
}

func NewOrganizationHandler(l *slog.Logger, svc *service.OrganizationService) *OrganizationHandler {
	return &OrganizationHandler{
		log: l,
		svc: svc,
	}
}

// GetOrganizationTree godoc
// @Summary Get organization tree
// @Description Returns complete flat organization structure with departments and employees for graph visualization. Employees include full details: positions, phones, manager references.
// @Tags organization
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.BaseResponse{data=dto.OrganizationTreeResponse} "Organization tree retrieved successfully"
// @Failure 401 {object} response.BaseResponse{error=response.ErrorInfo} "Missing or invalid JWT token"
// @Failure 403 {object} response.BaseResponse{error=response.ErrorInfo} "Insufficient permissions"
// @Failure 500 {object} response.BaseResponse{error=response.ErrorInfo} "Internal server error"
// @Router /api/organization/tree [get]
func (h *OrganizationHandler) GetOrganizationTree(w http.ResponseWriter, r *http.Request) {
	const op = "handlers.organization.GetOrganizationTree"
	log := h.log.With(
		slog.String("op", op),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	tree, err := h.svc.GetOrganizationTree(r.Context())
	if err != nil {
		log.Error("get tree failed", sl.Err(err))
		response.Send(w, r, response.Error(response.ErrInternal, "Failed to get organization tree"), http.StatusInternalServerError)
		return
	}

	log.Info("organization tree retrieved",
		slog.Int("departments", tree.Meta.TotalDepartments),
		slog.Int("employees", tree.Meta.TotalEmployees),
	)
	response.SendSuccess(w, r, tree)
}

func RegisterRoutes(r chi.Router, h *OrganizationHandler) {
	r.Route("/organization", func(r chi.Router) {
		r.Get("/tree", h.GetOrganizationTree)
	})
}
