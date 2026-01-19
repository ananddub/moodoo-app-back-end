package common

import (
	"fmt"
	"moodo/internal/common/dto"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

type ErrorResponse struct {
	Error       bool
	FailedField string
	Tag         string
	Value       interface{}
}

var validate *validator.Validate

func getValidator() *validator.Validate {
	if validate == nil {
		validate = validator.New(validator.WithRequiredStructEnabled())
	}

	return validate
}

func ValidateWithFiber(data any, c *fiber.Ctx) *dto.Error {
	if err := c.BodyParser(data); err != nil {
		fmt.Println("Body Parser Error:", err)
		return &dto.Error{
			Message:    "Invalid request payload",
			StatusCode: fiber.StatusBadRequest,
			Code:       fiber.StatusBadRequest,
			Error:      err,
		}
	}
	errs := validateStruct(data)
	if len(errs) > 0 {
		return &dto.Error{
			Message:    "Validation failed",
			StatusCode: fiber.StatusBadRequest,
			Code:       fiber.StatusBadRequest,
			Error:      errs,
		}
	}
	return nil
}

func validateStruct(data interface{}) []*ErrorResponse {
	validationErrors := []*ErrorResponse{}

	errs := getValidator().Struct(data)
	if errs != nil {
		if validationErrs, ok := errs.(validator.ValidationErrors); ok {

			for _, err := range validationErrs {
				var elem ErrorResponse
				elem.FailedField = err.Field()
				elem.Tag = err.Tag()
				elem.Value = err.Value()
				elem.Error = true
				validationErrors = append(validationErrors, &elem)
			}
		} else if _, ok := errs.(*validator.InvalidValidationError); ok {

			fmt.Printf("InvalidValidationError: %v\n", errs)
			validationErrors = append(validationErrors, &ErrorResponse{
				FailedField: "validation",
				Tag:         "invalid_type",
				Value:       errs.Error(),
				Error:       true,
			})
		} else {

			fmt.Printf("Unknown validation error type: %v\n", errs)
			validationErrors = append(validationErrors, &ErrorResponse{
				FailedField: "validation",
				Tag:         "unknown",
				Value:       errs.Error(),
				Error:       true,
			})
		}
	}

	return validationErrors
}
