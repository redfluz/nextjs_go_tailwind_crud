package handler

import (
	"nextjs-admin-go-tailwinds/go/internal/apps/service"
)

// Handler connects HTTP requests to application services.
type Handler struct{ service *service.Service }

// New creates an HTTP handler with its application service.
func New(applicationService *service.Service) *Handler {
	return &Handler{service: applicationService}
}
