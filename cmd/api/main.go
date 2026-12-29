package main

import (
	"log"
	"net/http"
	"time"

	"github.com/rieniter/orders-core/internal/transport/httpx"
)

func main() {
	mux := httpx.NewRouter()

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Printf("Server listen on port %v", server.Addr)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
