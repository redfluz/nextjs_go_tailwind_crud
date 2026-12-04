package service

import (
	"context"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

func (service *Service) Conversations(ctx context.Context, id int64) ([]models.User, error) {
	return service.repository.Conversations(ctx, id)
}

func (service *Service) Messages(ctx context.Context, id, contact int64) ([]models.Message, error) {
	return service.repository.Messages(ctx, id, contact)
}

func (service *Service) MessagesAfter(ctx context.Context, userID, contactID, afterMessageID int64) ([]models.Message, error) {
	return service.repository.MessagesAfter(ctx, userID, contactID, afterMessageID)
}

func (service *Service) SendMessage(ctx context.Context, from, to int64, text string, attachmentPath, attachmentType, originalName *string) (models.Message, error) {
	return service.repository.SendMessage(ctx, from, to, text, attachmentPath, attachmentType, originalName)
}

func (service *Service) Message(ctx context.Context, messageID int64) (models.Message, error) {
	return service.repository.Message(ctx, messageID)
}

func (service *Service) ConversationEventsAfter(ctx context.Context, userID, contactID, afterEventID int64) ([]models.ConversationEvent, error) {
	return service.repository.ConversationEventsAfter(ctx, userID, contactID, afterEventID)
}

func (service *Service) LatestConversationEventID(ctx context.Context, userID, contactID int64) (int64, error) {
	return service.repository.LatestConversationEventID(ctx, userID, contactID)
}

func (service *Service) MarkRead(ctx context.Context, id, contact int64) error {
	return service.repository.MarkRead(ctx, id, contact)
}

func (service *Service) DeleteMessage(ctx context.Context, id, message int64) error {
	return service.repository.DeleteMessage(ctx, id, message)
}

func (service *Service) DeleteConversation(ctx context.Context, id, contact int64) error {
	return service.repository.DeleteConversation(ctx, id, contact)
}

func (service *Service) UnreadCount(ctx context.Context, id int64) (int, error) {
	return service.repository.UnreadCount(ctx, id)
}

func (service *Service) UnreadCountExceptContact(ctx context.Context, id, contactID int64) (int, error) {
	return service.repository.UnreadCountExceptContact(ctx, id, contactID)
}

func (service *Service) UnreadMessages(ctx context.Context, id, excludedContactID int64) ([]models.UnreadMessage, error) {
	return service.repository.UnreadMessages(ctx, id, excludedContactID)
}
