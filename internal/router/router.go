package router

import (
	"go-gorilla-mux-server/internal/handler"

	"github.com/gorilla/mux"
)

func RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/", handler.HomeHandler)
	r.HandleFunc("/health", handler.HealthCheckHandler)
}
