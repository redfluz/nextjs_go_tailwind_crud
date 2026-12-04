package service

import (
	"context"
)

func (service *Service) SaveEmail(ctx context.Context, id int64, email string) error {
	return service.repository.SaveEmail(ctx, id, email)
}

func (service *Service) SavePassword(ctx context.Context, id int64, password string) error {
	return service.repository.SavePassword(ctx, id, password)
}
