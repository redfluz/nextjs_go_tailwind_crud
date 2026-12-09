package service

import (
	"context"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

func (service *Service) Activities(ctx context.Context, actorUserID int64, isAdmin bool) ([]models.Activity, error) {
	return service.repository.Activities(ctx, actorUserID, isAdmin)
}

func (service *Service) Audit(ctx context.Context, actorUserID int64, actor, description, event, subject string, changes map[string]any) error {
	return service.repository.Audit(ctx, actorUserID, actor, description, event, subject, changes)
}
