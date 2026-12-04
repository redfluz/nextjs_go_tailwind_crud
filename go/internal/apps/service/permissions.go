package service

import (
	"context"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

func (service *Service) Permissions(ctx context.Context) ([]models.Permission, error) {
	return service.repository.Permissions(ctx)
}

func (service *Service) SavePermissions(ctx context.Context, id int64, p map[int64]models.Permission) error {
	return service.repository.SavePermissions(ctx, id, p)
}

func (service *Service) HasPageAccess(context context.Context, userID int64, routePath, action string) (bool, error) {
	return service.repository.HasPageAccess(context, userID, routePath, action)
}
