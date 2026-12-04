package service

import (
	"context"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

func (service *Service) Activities(ctx context.Context) ([]models.Activity, error) {
	return service.repository.Activities(ctx)
}

func (service *Service) Audit(ctx context.Context, actor, description, event, subject string, changes map[string]any) error {
	return service.repository.Audit(ctx, actor, description, event, subject, changes)
}
