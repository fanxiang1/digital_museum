package main

import (
	"log"
	"net/http"
	"os"

	router "digital_museum/backend/internal/transport/http"
)

func main() {
	addr := os.Getenv("BACKEND_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	handler := router.NewRouter()
	log.Printf("backend listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
