package packet

type WebhookResponse struct {
	Message   string `json:"message"`
	Duplicate bool   `json:"duplicate,omitempty"`
}

type ErrorResponse struct {
	Message string `json:"error"`
	Status  int
}

func (e *ErrorResponse) Error() string {
	return e.Message
}

func (e *ErrorResponse) GetStatus() int {
	return e.Status
}
