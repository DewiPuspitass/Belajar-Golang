package exceptions

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

func ServiceException(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Message: message})
}

type ValidationError struct {
	Message string `json:"message"`
}

func HandleValidationErrors(w http.ResponseWriter, err error) {
	var errorsList []ErrorResponse

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, err := range validationErrors {
			message := ""
			switch err.Tag() {
			case "required":
				message = fmt.Sprintf("%s is required", err.Field())
			case "min":
				message = fmt.Sprintf("%s must be at least %s characters long", err.Field(), err.Param())
			case "max":
				message = fmt.Sprintf("%s must be at most %s characters long", err.Field(), err.Param())
			case "email":
				message = "Invalid email format"
			default:
				message = fmt.Sprintf("Field %s failed on tag %s", err.Field(), err.Tag())
			}
			errorsList = append(errorsList, ErrorResponse{
				Message: message,
			})
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(errorsList)
}
