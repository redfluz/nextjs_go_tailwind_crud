package route

import (
	"log"
	"net/http"

	"nextjs-admin-go-tailwinds/go/api"
)

func handler() http.Handler {
	apiHandler, err := api.Handler()
	if err != nil {
		log.Printf("Go API startup failed: %v", err)
		return nil
	}
	return apiHandler
}

func serve(w http.ResponseWriter, r *http.Request) {
	api := handler()
	if api == nil {
		http.Error(w, "Go API is unavailable. Check MySQL settings and the Next.js server log.", http.StatusServiceUnavailable)
		return
	}
	api.ServeHTTP(w, r)
}

func GET(w http.ResponseWriter, r *http.Request)    { serve(w, r) }
func POST(w http.ResponseWriter, r *http.Request)   { serve(w, r) }
func PUT(w http.ResponseWriter, r *http.Request)    { serve(w, r) }
func PATCH(w http.ResponseWriter, r *http.Request)  { serve(w, r) }
func DELETE(w http.ResponseWriter, r *http.Request) { serve(w, r) }
