package models

// APIResponse is the standard JSON response envelope
type APIResponse struct {
	Successful bool        `json:"successful"`
	ErrorCode  string      `json:"error_code"`
	Data       interface{} `json:"data"`
}
