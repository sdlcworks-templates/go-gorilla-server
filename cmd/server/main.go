package main

import (
	"fmt"
	"log"
	"net/http"

	"go-gorilla-mux-server/internal/server"
)

func main() {
	fmt.Println("Starting server...")
	s := server.New()
	log.Fatal(http.ListenAndServe(":8080", s.Router))
}
