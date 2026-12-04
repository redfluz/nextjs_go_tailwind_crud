package api

import (
	"net/http"
	"sync"

	"nextjs-admin-go-tailwinds/go/internal/apps/config"
	appdb "nextjs-admin-go-tailwinds/go/internal/apps/db"
	appRoute "nextjs-admin-go-tailwinds/go/internal/apps/route"
)

var (
	initMu sync.Mutex
	handler http.Handler
)

// Handler returns the process-wide HTTP API backed by the configured database.
func Handler() (http.Handler, error) {
	if handler != nil {
		return handler, nil
	}
	initMu.Lock()
	defer initMu.Unlock()
	if handler != nil {
		return handler, nil
	}
	config.Load()
	database, err := appdb.NewClient()
	if err != nil {
		return nil, err
	}
	handler = appRoute.Register(database)
	return handler, nil
}
