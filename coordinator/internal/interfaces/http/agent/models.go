package agent

// CallbackBody model for callback data from agent
// swagger:model CallbackBody
type CallbackBody struct {
	// User name
	// example:  "root
	User string `json:"user"`

	// Script path
	// example:  "/tmp/test.sh"
	Script string `json:"script"`

	// Action code
	// example: "execute"
	Action string `json:"action"`

	// Action timestamp
	// example: 2024-01-01T00:00:00Z
	Time string `json:"time"`
}

// ErrorResponse represents error response
// swagger:response errorResponse
type ErrorResponse struct {

	// Error message
	// example: invalid request
	Error string `json:"error"`

	// Error code
	// example: VALIDATION_ERROR
	Code string `json:"code,omitempty"`
}
