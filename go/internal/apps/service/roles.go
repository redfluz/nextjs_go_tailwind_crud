package service

import (
	"context"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

func (service *Service) Roles(ctx context.Context) ([]models.Role, error) {
	return service.repository.Roles(ctx)
}

func (service *Service) SaveRole(ctx context.Context, item *models.Role) error {
	return service.repository.SaveRole(ctx, item)
}

func (service *Service) DeleteRole(ctx context.Context, id int64) error {
	return service.repository.DeleteRole(ctx, id)
}
