package v1

import (
	"ledgerd/internal/services"
	"net/http"
)

type handlerV1 struct {
	service services.Service
}

type HandlerV1 interface {
	RecordTransfer(w http.ResponseWriter, r *http.Request)
}

func New(s *services.Service) HandlerV1 {
	return &handlerV1{
		service: *s,
	}
}
