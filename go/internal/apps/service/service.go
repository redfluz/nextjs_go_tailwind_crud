package service

import "nextjs-admin-go-tailwinds/go/internal/apps/repository"

// Service coordinates application operations across feature repositories.
type Service struct{ repository *repository.Repository }

// New creates the application service with its repositories.
func New(applicationRepository *repository.Repository) *Service {
	return &Service{repository: applicationRepository}
}
