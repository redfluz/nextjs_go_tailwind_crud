package main

import (
	"log"

	"nextjs-admin-go-tailwinds/go/internal/apps/config"
	"nextjs-admin-go-tailwinds/go/internal/apps/db"
)

func main() {
	config.Load()
	database, err := db.NewClient()
	if err != nil {
		log.Fatalf("connect to MySQL: %v", err)
	}
	defer database.Close()

	if err := db.Seed(database); err != nil {
		log.Fatalf("seed demo data: %v", err)
	}
	log.Print("demo roles and accounts are ready")
}
