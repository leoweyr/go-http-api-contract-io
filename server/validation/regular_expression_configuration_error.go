package validation

import (
	"net/http"

	"go.leoweyr.com/go-http-api-contract-io/v6/server/response"
	"go.leoweyr.com/go-http-api-contract-io/v6/validator"
)

var _ response.RespondableError = (*RegularExpressionConfigurationError)(nil)

type RegularExpressionConfigurationError struct {
	*validator.RegularExpressionConfigurationError
}

func NewRegularExpressionConfigurationError(configurationError *validator.RegularExpressionConfigurationError) *RegularExpressionConfigurationError {
	var respondableConfigurationError *RegularExpressionConfigurationError = &RegularExpressionConfigurationError{
		RegularExpressionConfigurationError: configurationError,
	}

	return respondableConfigurationError
}

func (configurationError *RegularExpressionConfigurationError) Unwrap() error {
	return configurationError.RegularExpressionConfigurationError
}

func (configurationError *RegularExpressionConfigurationError) StatusCode() int {
	return http.StatusInternalServerError
}

func (configurationError *RegularExpressionConfigurationError) Message() string {
	return "INTERNAL_ERROR"
}

func (configurationError *RegularExpressionConfigurationError) Details() any {
	return nil
}
