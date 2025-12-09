package http

import (
	"context"
	"fmt"
	"git.mytaxi.lk/type-b-assessment/infrastructure/http/handlers"
	"log"
	"net/http"
	"time"
)

var httpServer *http.Server

func StartRouter() {
	mux := http.NewServeMux()

	mux.Handle("/hello-world", handlers.NewHelloWorld())

	httpServer = &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	fmt.Println("Server starting on :8080")

	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(fmt.Sprintf("server Stopped: %+v", err))
	}
}

func StopRouter() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Fatal(`Failed to gracefully shutdown server`)
	}

	log.Println(`Gracefully shutting down server`)
}
