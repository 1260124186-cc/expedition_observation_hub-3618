package main

import (
	"example.com/expedition-observation-hub/internal/app"
	"example.com/expedition-observation-hub/internal/config"
	"log"
	"net/http"
)

func main() {
	cfg := config.Load()
	service := app.New()
	server := &http.Server{Addr: cfg.Address, Handler: service.Handler()}
	log.Printf("observation hub listening on %s", cfg.Address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
