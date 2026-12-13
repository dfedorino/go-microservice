package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-microservice/handlers"
	"go-microservice/metrics"
	"go-microservice/services"
	"go-microservice/utils"

	"github.com/gorilla/mux"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	notify, err := services.NewNotificationSink(ctx)
	if err != nil {
		return err
	}
	audit := utils.NewAuditLog(log.Default(), notify)
	defer audit.Close()

	router := mux.NewRouter()
	httpMetrics := metrics.NewHTTPMetrics()
	router.Handle("/metrics", httpMetrics.Handler()).Methods(http.MethodGet)
	router.Use(httpMetrics.Middleware, utils.NewRateLimitMiddleware(1000, 5000))
	router.NotFoundHandler = httpMetrics.Middleware(http.NotFoundHandler())
	router.MethodNotAllowedHandler = httpMetrics.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}))
	handlers.NewUserHandler(services.NewUserService(), audit).Register(router)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Printf("listening on %s", server.Addr)
	serverError := make(chan error, 1)
	go func() {
		serverError <- server.ListenAndServe()
	}()

	select {
	case err := <-serverError:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
