package validate

import (
	"errors"
	"fmt"

	"git.myservermanager.com/varakh/upda/internal/str"
	"github.com/go-playground/validator/v10"
)

var (
	v = validator.New(validator.WithRequiredStructEnabled())
)

// ValidOrError validates the input struct and returns an err if there are any validation errors
func ValidOrError(i interface{}) error {
	if err := v.Struct(i); err != nil {
		return fmt.Errorf("validation error: %v (%w)", str.ValuesString(ValidatorErrorToMap(err)), err)
	}

	return nil
}

func ValidatorErrorToMap(err error) map[string]string {
	var errs validator.ValidationErrors

	errorMap := make(map[string]string)

	ok := errors.As(err, &errs)

	if !ok {
		return errorMap
	}

	for _, v := range errs {
		key, txt := ErrorToText(&v)
		errorMap[key] = txt
	}

	return errorMap
}

func ErrorToText(e *validator.FieldError) (string, string) {
	x := *e

	switch x.Tag() {
	case "required":
		return x.Field(), x.Field() + " is required"
	case "max":
		return x.Field(), fmt.Sprintf("%s cannot be longer than %s", x.Field(), x.Param())
	case "min":
		return x.Field(), fmt.Sprintf("%s must be longer than %s", x.Field(), x.Param())
	case "len":
		return x.Field(), fmt.Sprintf("%s must be %s characters long", x.Field(), x.Param())
	case "uuid4":
		return x.Field(), x.Field() + " must a valid uuidv4"
	}
	return x.Field(), x.Field() + " is not valid"
}
