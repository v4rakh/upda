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
	"github.com/go-playground/validator/v10"
)

func AbortWithValidatorPayload(c *gin.Context, err error) {
	var errs validator.ValidationErrors
	errors.As(err, &errs)

	errorMap := make(map[string]string)
	for _, v := range errs {
		key, txt := validate.ErrorToText(&v)
		errorMap[key] = txt
	}

	resErr := service_error.NewServiceError(service_error.ErrCodeIllegalArgument, fmt.Errorf("validation error: %v (%w)", str.ValuesString(errorMap), err))
	c.Header(api.HeaderContentType, api.HeaderContentTypeApplicationJson)
	_ = c.AbortWithError(http.StatusBadRequest, resErr)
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
