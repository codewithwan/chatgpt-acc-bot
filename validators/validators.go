package validators

import (
	"chatgpt-account-bot/errors"
)

func ValidatePassword(password string) *errors.AppError {
	if len(password) < 12 {
		return errors.NewValidationError("Password sequence must contain at least 12 characters to meet constraints.")
	}
	return nil
}

func ValidateCount(count int) *errors.AppError {
	if count <= 0 {
		return errors.NewValidationError("Worker instance constraint violated: must specify a value greater than 0.")
	}
	if count > 5 {
		return errors.NewValidationError("Worker instance constraint violated: maximum 5 automated accounts per request 📦.")
	}
	return nil
}
