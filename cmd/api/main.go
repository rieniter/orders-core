package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	user "github.com/rieniter/orders-core/internal/user"
)

func helloWorld(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello world")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", helloWorld)
	user.RegisterHandle(mux)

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
