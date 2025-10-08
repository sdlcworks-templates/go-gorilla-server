package server

import (
	"go-gorilla-mux-server/internal/router"

	"github.com/gorilla/mux"
)

type Server struct {
	Router *mux.Router
}

func New() *Server {
	s := &Server{
		Router: mux.NewRouter(),
	}
	router.RegisterRoutes(s.Router)
	return s
}
