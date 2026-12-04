package handler

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"nextjs-admin-go-tailwinds/go/internal/apps/config"
	"nextjs-admin-go-tailwinds/go/internal/apps/session"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

type unreadCountEvent struct {
	Type        string                 `json:"type"`
	UnreadCount int                    `json:"unread_count"`
	Notify      bool                   `json:"notify"`
	Messages    []models.UnreadMessage `json:"messages"`
}

func (handler *Handler) Notifications(response http.ResponseWriter, request *http.Request) {
	sessionCookie, err := request.Cookie("admin_session")
	if err != nil {
		http.Error(response, "Sign in to continue", http.StatusUnauthorized)
		return
	}
	userID, valid := session.UserID(sessionCookie.Value)
	if !valid {
		http.Error(response, "Your session expired. Sign in again", http.StatusUnauthorized)
		return
	}
	if _, err := handler.service.User(request.Context(), userID); err != nil {
		http.Error(response, "Sign in to continue", http.StatusUnauthorized)
		return
	}
	activeContactID, _ := strconv.ParseInt(request.URL.Query().Get("active_contact"), 10, 64)
	if activeContactID == userID || activeContactID < 1 {
		activeContactID = 0
	}
	countUnread := func(ctx context.Context) (int, error) {
		if activeContactID > 0 {
			return handler.service.UnreadCountExceptContact(ctx, userID, activeContactID)
		}
		return handler.service.UnreadCount(ctx, userID)
	}
	loadUnreadMessages := func(ctx context.Context) ([]models.UnreadMessage, error) {
		return handler.service.UnreadMessages(ctx, userID, activeContactID)
	}
	unreadCount, err := countUnread(request.Context())
	if err != nil {
		http.Error(response, "Could not read message count", http.StatusInternalServerError)
		return
	}
	unreadMessages, err := loadUnreadMessages(request.Context())
	if err != nil {
		http.Error(response, "Could not read unread messages", http.StatusInternalServerError)
		return
	}

	allowedOrigins := strings.Split(config.Get("REALTIME_ALLOWED_ORIGINS", "localhost:3000,127.0.0.1:3000"), ",")
	for index, origin := range allowedOrigins {
		allowedOrigins[index] = strings.TrimSpace(origin)
	}
	connection, err := websocket.Accept(response, request, &websocket.AcceptOptions{OriginPatterns: allowedOrigins})
	if err != nil {
		return
	}
	defer connection.Close(websocket.StatusNormalClosure, "")
	writeContext, cancelWrite := context.WithTimeout(request.Context(), 5*time.Second)
	writeError := wsjson.Write(writeContext, connection, unreadCountEvent{
		Type: "unread.count", UnreadCount: unreadCount, Messages: unreadMessages,
	})
	cancelWrite()
	if writeError != nil {
		return
	}

	connectionContext, cancelConnection := context.WithCancel(context.Background())
	defer cancelConnection()
	go func() {
		for {
			if _, _, readError := connection.Read(connectionContext); readError != nil {
				cancelConnection()
				return
			}
		}
	}()

	pollInterval := time.NewTicker(750 * time.Millisecond)
	defer pollInterval.Stop()
	for {
		select {
		case <-connectionContext.Done():
			return
		case <-pollInterval.C:
			currentCount, countError := countUnread(connectionContext)
			if countError != nil {
				_ = connection.Close(websocket.StatusInternalError, "Could not refresh message count")
				return
			}
			currentMessages, messagesError := loadUnreadMessages(connectionContext)
			if messagesError != nil {
				_ = connection.Close(websocket.StatusInternalError, "Could not refresh unread messages")
				return
			}
			if currentCount == unreadCount && slices.Equal(currentMessages, unreadMessages) {
				continue
			}
			writeContext, cancelWrite := context.WithTimeout(connectionContext, 5*time.Second)
			writeError := wsjson.Write(writeContext, connection, unreadCountEvent{
				Type:        "unread.count",
				UnreadCount: currentCount,
				Notify:      hasNewUnreadMessage(currentMessages, unreadMessages),
				Messages:    currentMessages,
			})
			cancelWrite()
			if writeError != nil {
				return
			}
			unreadCount = currentCount
			unreadMessages = currentMessages
		}
	}
}

func hasNewUnreadMessage(current, previous []models.UnreadMessage) bool {
	previousIDs := make(map[int64]struct{}, len(previous))
	for _, message := range previous {
		previousIDs[message.ID] = struct{}{}
	}
	for _, message := range current {
		if _, exists := previousIDs[message.ID]; !exists {
			return true
		}
	}
	return false
}
