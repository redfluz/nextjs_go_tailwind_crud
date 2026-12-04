package route

import (
	"net/http"

	"nextjs-admin-go-tailwinds/go/internal/apps/realtime/handler"
	"nextjs-admin-go-tailwinds/go/internal/apps/service"
)

func Register(applicationService *service.Service) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws/messages", handler.New(applicationService).Messages)
	mux.HandleFunc("GET /ws/notifications", handler.New(applicationService).Notifications)
	return mux
}
