package main

import (
	"errors"
	"log"
	"net/http"
	"time"

	"go-microservice/handlers"
	"go-microservice/services"

	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()
	handlers.NewUserHandler(services.NewUserService()).Register(router)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Printf("listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
