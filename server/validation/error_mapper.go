package validation

import (
	"errors"

	"go.leoweyr.com/go-http-api-contract-io/v6/server/response"
	"go.leoweyr.com/go-http-api-contract-io/v6/validator"
)

// FormatValidationError maps a payload validation error to a RespondableError.
func FormatValidationError(validationError error) response.RespondableError {
	var configurationError *validator.RegularExpressionConfigurationError

	if errors.As(validationError, &configurationError) {
		return NewRegularExpressionConfigurationError(configurationError)
	}

	var details map[string]string = validator.SharedEngine().FormatValidationErrors(validationError)

	return NewValidationError(details)
}

// FormatHeaderValidationError maps a header validation error to a RespondableError.
func FormatHeaderValidationError(validationError error) response.RespondableError {
	var configurationError *validator.RegularExpressionConfigurationError

	if errors.As(validationError, &configurationError) {
		return NewRegularExpressionConfigurationError(configurationError)
	}

	var details map[string]string = validator.SharedEngine().FormatValidationErrors(validationError)

	return NewHeaderValidationError(details)
}
