package httputil

// ErrorResponse represents a structured error response.
type ErrorResponse struct {
	// Code is a stable identifier clients can match on, such as
	// "invalid_csrf_token". Empty means the error has none, and leaves it out of
	// the response.
	Code string `json:"code,omitempty"`

	Message string `json:"message"`
}

// Error implements [error].
func (e *ErrorResponse) Error() string {
	return e.Message
}
