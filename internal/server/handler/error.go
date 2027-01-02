package handler

import (
	"errors"
	"fmt"
	"net/http"

	"git.myservermanager.com/varakh/upda/api"
	"git.myservermanager.com/varakh/upda/internal/server/service_error"
	"git.myservermanager.com/varakh/upda/internal/str"
	"git.myservermanager.com/varakh/upda/internal/validate"
	"github.com/gin-gonic/gin"
)

func AbortWithValidatorPayload(c *gin.Context, err error) {
	errorMap := validate.ValidatorErrorToMap(err)
	resErr := service_error.NewServiceError(service_error.ErrCodeIllegalArgument, fmt.Errorf("validation error: %v (%w)", str.ValuesString(errorMap), err))
	AbortWithError(c, http.StatusBadRequest, resErr)
}

// AbortWithError hands err to the error middleware, which answers it as JSON. gin sends the headers as it aborts, so the
// content type must be set here, the middleware is too late for it.
func AbortWithError(c *gin.Context, status int, err error) {
	c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
	_ = c.AbortWithError(status, err)
}

func ToHttpStatus(err error) int {
	var e *service_error.ServiceError
	switch {
	case errors.As(err, &e):
		switch e.Status {
		case service_error.ErrCodeIllegalArgument:
			return http.StatusBadRequest
		case service_error.ErrCodeUnauthorized:
			return http.StatusUnauthorized
		case service_error.ErrCodeForbidden:
			return http.StatusForbidden
		case service_error.ErrCodeNotFound:
			return http.StatusNotFound
		case service_error.ErrCodeMethodNotAllowed:
			return http.StatusMethodNotAllowed
		case service_error.ErrCodeConflict:
			return http.StatusConflict
		case service_error.ErrCodeUnprocessable:
			return http.StatusUnprocessableEntity
		case service_error.ErrCodeTooManyRequests:
			return http.StatusTooManyRequests
		case service_error.ErrCodeGeneral:
			return http.StatusInternalServerError
		}
	default:
		return http.StatusInternalServerError
	}

	return -1
}

func CodeToStr(err error) string {
	var e *service_error.ServiceError
	ok := errors.As(err, &e)

	if ok {
		return string(e.Status)
	}

	return string(service_error.ErrCodeGeneral)
}
