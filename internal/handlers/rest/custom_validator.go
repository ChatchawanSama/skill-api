package rest

import (
	"errors"
	"reflect"
	"slices"
	"strings"

	"github.com/fusic/skill-api/internal/constants"
	"github.com/go-playground/validator/v10"
)

type CustomValidator struct {
	v *validator.Validate
}

func NewValidator() *CustomValidator {
	v := validator.New()

	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		return strings.Split(field.Tag.Get("json"), ",")[0]
	})
	v.RegisterValidation("loan_purpose", func(fl validator.FieldLevel) bool {
		return slices.Contains(constants.ValidLoanPurposes(), constants.LoanPurpose(fl.Field().String()))
	})
	return &CustomValidator{v}
}

func (cv *CustomValidator) Validate(i interface{}) error {
	err := cv.v.Struct(i)
	if err == nil {
		return nil
	}

	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return err
	}

	var missing, invalid []string
	for _, fieldErr := range verrs {
		if fieldErr.Tag() == "required" {
			missing = append(missing, fieldErr.Field())
		} else {
			invalid = append(invalid, fieldErr.Field())
		}
	}

	var errMsg string
	if len(missing) > 0 {
		errMsg = "missing required fields: " + strings.Join(missing, ", ")
	} else if len(invalid) > 0 {
		errMsg = invalid[0] + " must be a valid " + invalid[0]
	}

	return errors.New(errMsg)
}