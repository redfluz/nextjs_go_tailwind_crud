package main

import (
	"log"
	"net/http"

	"nextjs-admin-go-tailwinds/go/internal/apps/config"
	"nextjs-admin-go-tailwinds/go/internal/apps/db"
	"nextjs-admin-go-tailwinds/go/internal/apps/realtime/route"
	"nextjs-admin-go-tailwinds/go/internal/apps/repository"
	"nextjs-admin-go-tailwinds/go/internal/apps/service"
)

func main() {
	config.Load()
	database, err := db.NewClient()
	if err != nil {
		log.Fatalf("start realtime database: %v", err)
	}
	defer database.Close()

	applicationService := service.New(repository.New(database))
	address := config.Get("REALTIME_ADDR", ":8081")
	log.Printf("Go WebSocket server listening on %s", address)
	if err := http.ListenAndServe(address, route.Register(applicationService)); err != nil {
		log.Fatal(err)
	}
}
