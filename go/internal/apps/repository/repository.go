package repository

import (
	"github.com/jmoiron/sqlx"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

// Repository provides database access for the application.
type Repository struct{ db *sqlx.DB }

// New creates a repository using the shared SQL connection.
func New(database *sqlx.DB) *Repository {
	return &Repository{db: database}
}

type (
	User       = models.User
	Role       = models.Role
	Page       = models.Page
	Permission = models.Permission
	NavPage    = models.NavPage
	Activity   = models.Activity
	Message    = models.Message
)
