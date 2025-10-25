package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	routes "github.com/nmedarevic/htmx-golang-playground/modules/count/routes"
	services "github.com/nmedarevic/htmx-golang-playground/modules/count/services"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))

	cs := services.NewCount(log)
	h := routes.New(log, cs)

	// Add session middleware.

	server := &http.Server{
		Addr:         "localhost:9000",
		Handler:      h,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 10,
	}

	fmt.Printf("Listening on %v\n", server.Addr)
	server.ListenAndServe()
}
