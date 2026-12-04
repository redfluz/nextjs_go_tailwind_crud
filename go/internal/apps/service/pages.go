package service

import (
	"context"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

func (service *Service) Pages(ctx context.Context) ([]models.Page, error) {
	return service.repository.Pages(ctx)
}

func (service *Service) SavePage(ctx context.Context, item *models.Page) error {
	return service.repository.SavePage(ctx, item)
}

func (service *Service) DeletePage(ctx context.Context, id int64) error {
	return service.repository.DeletePage(ctx, id)
}
