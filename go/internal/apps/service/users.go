package service

import (
	"context"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

func (service *Service) User(ctx context.Context, id int64) (models.User, error) {
	return service.repository.User(ctx, id)
}

func (service *Service) UserWithUnreadCount(ctx context.Context, id int64) (models.User, error) {
	return service.repository.UserWithUnreadCount(ctx, id)
}

func (service *Service) UserByEmail(ctx context.Context, email string) (models.User, error) {
	return service.repository.UserByEmail(ctx, email)
}

func (service *Service) Users(ctx context.Context) ([]models.User, error) {
	return service.repository.Users(ctx)
}

func (service *Service) SaveUser(ctx context.Context, item *models.User, role string) error {
	return service.repository.SaveUser(ctx, item, role)
}

func (service *Service) DeleteUser(ctx context.Context, id int64) error {
	return service.repository.DeleteUser(ctx, id)
}
