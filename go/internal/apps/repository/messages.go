package repository

import (
	"context"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

func (repository *Repository) Conversations(context context.Context, userID int64) ([]User, error) {
	items := make([]User, 0)
	err := repository.db.SelectContext(context, &items, `SELECT DISTINCT u.id,u.name,u.email FROM users u JOIN messages m ON ((m.sender_id=? AND m.receiver_id=u.id) OR (m.receiver_id=? AND m.sender_id=u.id)) ORDER BY u.name`, userID, userID)
	return items, err
}

func (repository *Repository) Messages(context context.Context, userID, contactID int64) ([]Message, error) {
	items := make([]Message, 0)
	err := repository.db.SelectContext(context, &items, `SELECT m.id,m.sender_id,m.receiver_id,m.message,m.attachment,m.attachment_type,m.original_name,m.is_read,m.created_at,u.name AS sender_name FROM messages m JOIN users u ON u.id=m.sender_id WHERE ((m.sender_id=? AND m.receiver_id=?) OR (m.sender_id=? AND m.receiver_id=?)) ORDER BY m.id`, userID, contactID, contactID, userID)
	return items, err
}

func (repository *Repository) MessagesAfter(context context.Context, userID, contactID, afterMessageID int64) ([]Message, error) {
	items := make([]Message, 0)
	err := repository.db.SelectContext(context, &items, `SELECT m.id,m.sender_id,m.receiver_id,m.message,m.attachment,m.attachment_type,m.original_name,m.is_read,m.created_at,u.name AS sender_name FROM messages m JOIN users u ON u.id=m.sender_id WHERE ((m.sender_id=? AND m.receiver_id=?) OR (m.sender_id=? AND m.receiver_id=?)) AND m.id>? ORDER BY m.id`, userID, contactID, contactID, userID, afterMessageID)
	return items, err
}

func (repository *Repository) SendMessage(context context.Context, from, to int64, message string, attachmentPath, attachmentType, originalName *string) (Message, error) {
	res, err := repository.db.ExecContext(context, `INSERT INTO messages(sender_id,receiver_id,message,attachment,attachment_type,original_name) VALUES(?,?,?,?,?,?)`, from, to, message, attachmentPath, attachmentType, originalName)
	if err != nil {
		return Message{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Message{}, err
	}
	var item Message
	err = repository.db.GetContext(context, &item, `SELECT m.id,m.sender_id,m.receiver_id,m.message,m.attachment,m.attachment_type,m.original_name,m.is_read,m.created_at,u.name AS sender_name FROM messages m JOIN users u ON u.id=m.sender_id WHERE m.id=?`, id)
	return item, err
}

func (repository *Repository) Message(context context.Context, messageID int64) (Message, error) {
	var item Message
	err := repository.db.GetContext(context, &item, `SELECT m.id,m.sender_id,m.receiver_id,m.message,m.attachment,m.attachment_type,m.original_name,m.is_read,m.created_at,u.name AS sender_name FROM messages m JOIN users u ON u.id=m.sender_id WHERE m.id=?`, messageID)
	return item, err
}

func (repository *Repository) MarkRead(context context.Context, userID, contactID int64) error {
	_, err := repository.db.ExecContext(context, `UPDATE messages SET is_read=1 WHERE sender_id=? AND receiver_id=? AND is_read=0`, contactID, userID)
	return err
}

func (repository *Repository) DeleteMessage(context context.Context, userID, id int64) error {
	_, err := repository.db.ExecContext(context, `DELETE FROM messages WHERE id=? AND (sender_id=? OR receiver_id=?)`, id, userID, userID)
	return err
}

func (repository *Repository) DeleteConversation(context context.Context, userID, contactID int64) error {
	transaction, err := repository.db.BeginTxx(context, nil)
	if err != nil {
		return err
	}
	defer transaction.Rollback()
	if _, err := transaction.ExecContext(context, `DELETE FROM messages WHERE (sender_id=? AND receiver_id=?) OR (sender_id=? AND receiver_id=?)`, userID, contactID, contactID, userID); err != nil {
		return err
	}
	if _, err := transaction.ExecContext(context, `INSERT INTO conversation_events(user_id,contact_id,event_type) VALUES(?,?,'conversation.deleted'),(?,?,'conversation.deleted')`, userID, contactID, contactID, userID); err != nil {
		return err
	}
	return transaction.Commit()
}

func (repository *Repository) ConversationEventsAfter(context context.Context, userID, contactID, afterEventID int64) ([]models.ConversationEvent, error) {
	events := make([]models.ConversationEvent, 0)
	err := repository.db.SelectContext(context, &events, `SELECT id,event_type,user_id,contact_id FROM conversation_events WHERE user_id=? AND contact_id=? AND id>? ORDER BY id`, userID, contactID, afterEventID)
	return events, err
}

func (repository *Repository) LatestConversationEventID(context context.Context, userID, contactID int64) (int64, error) {
	var eventID int64
	err := repository.db.GetContext(context, &eventID, `SELECT COALESCE(MAX(id),0) FROM conversation_events WHERE user_id=? AND contact_id=?`, userID, contactID)
	return eventID, err
}

func (repository *Repository) UnreadCount(context context.Context, userID int64) (int, error) {
	var count int
	err := repository.db.GetContext(context, &count, `SELECT COUNT(*) FROM messages WHERE receiver_id=? AND is_read=0`, userID)
	return count, err
}

func (repository *Repository) UnreadCountExceptContact(context context.Context, userID, contactID int64) (int, error) {
	var count int
	err := repository.db.GetContext(context, &count, `SELECT COUNT(*) FROM messages WHERE receiver_id=? AND is_read=0 AND sender_id<>?`, userID, contactID)
	return count, err
}

func (repository *Repository) UnreadMessages(context context.Context, userID, excludedContactID int64) ([]models.UnreadMessage, error) {
	items := make([]models.UnreadMessage, 0)
	err := repository.db.SelectContext(context, &items, `SELECT m.id,u.id AS sender_id,u.name AS sender_name,COALESCE(NULLIF(m.message,''),CASE WHEN m.attachment_type='image' THEN 'Sent an image' ELSE 'Sent an attachment' END) AS preview,m.created_at FROM messages m JOIN users u ON u.id=m.sender_id WHERE m.receiver_id=? AND m.is_read=0 AND (?=0 OR m.sender_id<>?) ORDER BY m.id DESC LIMIT 20`, userID, excludedContactID, excludedContactID)
	return items, err
}
