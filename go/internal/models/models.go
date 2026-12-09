package models

import "time"

type User struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Email       string    `json:"email" db:"email"`
	Password    string    `json:"-" db:"password"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
	RoleID      int64     `json:"role_id" db:"role_id"`
	Role        string    `json:"role,omitempty" db:"role"`
	IsAdmin     bool      `json:"is_admin" db:"is_admin"`
	UnreadCount int       `json:"-" db:"unread_count"`
}

type Role struct {
	ID      int64  `json:"id" db:"id"`
	Name    string `json:"name" db:"name"`
	IsAdmin bool   `json:"is_admin" db:"is_admin"`
}

type Page struct {
	ID        int64  `json:"id" db:"id"`
	Name      string `json:"name" db:"name"`
	RoutePath string `json:"route_path" db:"route_path"`
	Icon      string `json:"icon" db:"icon"`
	Order     int    `json:"order" db:"page_order"`
}

type Permission struct {
	RoleID    int64  `json:"role_id" db:"role_id"`
	RoleName  string `json:"role_name" db:"role_name"`
	PageID    int64  `json:"page_id" db:"page_id"`
	PageName  string `json:"page_name" db:"page_name"`
	RoutePath string `json:"route_path,omitempty" db:"route_path"`
	CanRead   bool   `json:"can_read" db:"can_read"`
	CanAdd    bool   `json:"can_add" db:"can_add"`
	CanUpdate bool   `json:"can_update" db:"can_update"`
	CanRemove bool   `json:"can_remove" db:"can_remove"`
}

type NavPage struct {
	Name      string `json:"name" db:"name"`
	RoutePath string `json:"route_path" db:"route_path"`
	Icon      string `json:"icon" db:"icon"`
	CanRead   bool   `json:"can_read" db:"can_read"`
	CanAdd    bool   `json:"can_add" db:"can_add"`
	CanUpdate bool   `json:"can_update" db:"can_update"`
	CanRemove bool   `json:"can_remove" db:"can_remove"`
}

type Activity struct {
	ID          int64          `json:"id" db:"id"`
	Description string         `json:"description" db:"description"`
	Event       string         `json:"event" db:"event"`
	Actor       string         `json:"actor" db:"actor"`
	ActorUserID *int64         `json:"actor_user_id" db:"actor_user_id"`
	Subject     string         `json:"subject" db:"subject"`
	Changes     map[string]any `json:"attribute_changes" db:"-"`
	CreatedAt   time.Time      `json:"created_at" db:"created_at"`
}

type Message struct {
	ID             int64     `json:"id" db:"id"`
	SenderID       int64     `json:"sender_id" db:"sender_id"`
	ReceiverID     int64     `json:"receiver_id" db:"receiver_id"`
	Message        string    `json:"message" db:"message"`
	Attachment     *string   `json:"attachment" db:"attachment"`
	AttachmentType *string   `json:"attachment_type" db:"attachment_type"`
	OriginalName   *string   `json:"original_name" db:"original_name"`
	IsRead         bool      `json:"is_read" db:"is_read"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	SenderName     string    `json:"sender_name" db:"sender_name"`
}

type UnreadMessage struct {
	ID         int64     `json:"message_id" db:"id"`
	SenderID   int64     `json:"sender_id" db:"sender_id"`
	SenderName string    `json:"sender_name" db:"sender_name"`
	Preview    string    `json:"preview" db:"preview"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

type ConversationEvent struct {
	ID        int64  `json:"id" db:"id"`
	Type      string `json:"type" db:"event_type"`
	UserID    int64  `json:"user_id" db:"user_id"`
	ContactID int64  `json:"contact_id" db:"contact_id"`
}
