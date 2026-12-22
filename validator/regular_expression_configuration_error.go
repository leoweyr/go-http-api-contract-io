package validator

import "fmt"

// RegularExpressionConfigurationError indicates an invalid or incomplete regexp validation tag declaration.
type RegularExpressionConfigurationError struct {
	cause error
}

func NewRegularExpressionConfigurationError(cause error) *RegularExpressionConfigurationError {
	return &RegularExpressionConfigurationError{cause: cause}
}

func (configurationError *RegularExpressionConfigurationError) Error() string {
	return fmt.Sprintf("regular expression configuration: %v", configurationError.cause)
}

func (configurationError *RegularExpressionConfigurationError) Unwrap() error {
	return configurationError.cause
}
