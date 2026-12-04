package wire

import (
	"github.com/jmoiron/sqlx"
	"nextjs-admin-go-tailwinds/go/internal/apps/handler"
	"nextjs-admin-go-tailwinds/go/internal/apps/repository"
	"nextjs-admin-go-tailwinds/go/internal/apps/service"
)

func API(db *sqlx.DB) *handler.Handler { return handler.New(service.New(repository.New(db))) }
