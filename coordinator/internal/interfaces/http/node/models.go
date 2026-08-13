package node

// CreateScriptBody model for creating script on host and motinoring them
// swagger:model CreateScriptBody
type CreateScriptBody struct {
	// host ip
	// example:  "192.168.1.10"
	Host string `json:"host"`

	// user for ssh login
	// example:  "root"
	User string `json:"user"`

	// password for ssh login
	Password string `json:"password"`

	// file name to upload and monitor
	// example: "template1"
	Template string `json:"template"`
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
