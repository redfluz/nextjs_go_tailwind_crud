package main

import (
	"log"
	"os"

	"nextjs-admin-go-tailwinds/go/internal/apps/config"
	"nextjs-admin-go-tailwinds/go/internal/apps/db"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "up" {
		log.Fatal("usage: go run ./go/cmd/migrate up")
	}

	config.Load()
	database, err := db.NewClient()
	if err != nil {
		log.Fatalf("connect to MySQL: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("run migrations: %v", err)
	}
	log.Print("database migrations are up to date")
}
