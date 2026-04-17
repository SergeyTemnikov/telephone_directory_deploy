package response

import (
	"net/http"

	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
)

func Send(w http.ResponseWriter, r *http.Request, resp BaseResponse, statusCode int) {
	render.Status(r, statusCode)
	render.JSON(w, r, resp)
}

func StatusForError(code string) int {
	switch code {
	case ErrValidationFailed, ErrInvalidEmail, ErrInvalidDate:
		return http.StatusUnprocessableEntity // 422
	case ErrUnauthorized, ErrTokenExpired:
		return http.StatusUnauthorized // 401
	case ErrForbidden:
		return http.StatusForbidden // 403
	case ErrNotFound:
		return http.StatusNotFound // 404
	case ErrAlreadyExists, ErrConflict:
		return http.StatusConflict // 409
	case ErrInternal, ErrDatabase:
		return http.StatusInternalServerError // 500
	case ErrTimeout:
		return http.StatusRequestTimeout // 408
	default:
		return http.StatusBadRequest // 400
	}
}

func SendSuccess(w http.ResponseWriter, r *http.Request, data interface{}) {
	Send(w, r, Success(data), http.StatusOK)
}

func SendSuccessWithMeta(w http.ResponseWriter, r *http.Request, data interface{}, meta *Meta) {
	Send(w, r, SuccessWithMeta(data, meta), http.StatusOK)
}

func SendCreated(w http.ResponseWriter, r *http.Request, data interface{}) {
	Send(w, r, Success(data), http.StatusCreated)
}

func SendValidationError(w http.ResponseWriter, r *http.Request, errs validator.ValidationErrors) {
	Send(w, r, ValidationError(errs), http.StatusUnprocessableEntity)
}

func SendNotFound(w http.ResponseWriter, r *http.Request, resource string) {
	Send(w, r, Error(ErrNotFound, resource+" not found"), http.StatusNotFound)
}

func SendInternal(w http.ResponseWriter, r *http.Request, msg string) {
	Send(w, r, Error(ErrInternal, msg), http.StatusInternalServerError)
}
