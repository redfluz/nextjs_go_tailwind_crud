package handler

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"nextjs-admin-go-tailwinds/go/internal/apps/service"
	"nextjs-admin-go-tailwinds/go/internal/apps/session"
	"nextjs-admin-go-tailwinds/go/internal/models"
)

type Handler struct {
	service *service.Service
}

func New(applicationService *service.Service) *Handler {
	return &Handler{service: applicationService}
}

type messageEvent struct {
	Type      string          `json:"type"`
	Message   *models.Message `json:"message,omitempty"`
	ContactID int64           `json:"contact_id,omitempty"`
}

func (handler *Handler) Messages(response http.ResponseWriter, request *http.Request) {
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

	contactID, err := strconv.ParseInt(request.URL.Query().Get("contact"), 10, 64)
	if err != nil || contactID < 1 || contactID == userID {
		http.Error(response, "Invalid contact", http.StatusBadRequest)
		return
	}
	afterMessageID, _ := strconv.ParseInt(request.URL.Query().Get("after"), 10, 64)
	if afterMessageID < 0 {
		afterMessageID = 0
	}
	afterEventID, _ := strconv.ParseInt(request.URL.Query().Get("events_after"), 10, 64)
	if afterEventID < 0 {
		afterEventID = 0
	}
	if _, err := handler.service.User(request.Context(), userID); err != nil {
		http.Error(response, "Sign in to continue", http.StatusUnauthorized)
		return
	}
	if _, err := handler.service.User(request.Context(), contactID); err != nil {
		http.Error(response, "User not found", http.StatusNotFound)
		return
	}
	if request.URL.Query().Get("events_after") == "" {
		afterEventID, err = handler.service.LatestConversationEventID(request.Context(), userID, contactID)
		if err != nil {
			http.Error(response, "Could not prepare chat updates", http.StatusInternalServerError)
			return
		}
	}

	allowedOrigins := strings.Split(environment("REALTIME_ALLOWED_ORIGINS", "localhost:3000,127.0.0.1:3000"), ",")
	for index, origin := range allowedOrigins {
		allowedOrigins[index] = strings.TrimSpace(origin)
	}
	connection, err := websocket.Accept(response, request, &websocket.AcceptOptions{OriginPatterns: allowedOrigins})
	if err != nil {
		return
	}
	defer connection.Close(websocket.StatusNormalClosure, "")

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
			events, eventError := handler.service.ConversationEventsAfter(connectionContext, userID, contactID, afterEventID)
			if eventError != nil {
				_ = connection.Close(websocket.StatusInternalError, "Could not load conversation updates")
				return
			}
			for _, event := range events {
				writeContext, cancelWrite := context.WithTimeout(connectionContext, 5*time.Second)
				writeError := wsjson.Write(writeContext, connection, messageEvent{Type: event.Type, ContactID: event.ContactID})
				cancelWrite()
				if writeError != nil {
					return
				}
				afterEventID = event.ID
			}
			messages, queryError := handler.service.MessagesAfter(connectionContext, userID, contactID, afterMessageID)
			if queryError != nil {
				_ = connection.Close(websocket.StatusInternalError, "Could not load new messages")
				return
			}
			markedIncomingRead := false
			for _, message := range messages {
				if message.ReceiverID == userID && !markedIncomingRead {
					if markError := handler.service.MarkRead(connectionContext, userID, contactID); markError != nil {
						_ = connection.Close(websocket.StatusInternalError, "Could not mark the conversation read")
						return
					}
					markedIncomingRead = true
				}
				if message.ReceiverID == userID {
					message.IsRead = true
				}
				writeContext, cancelWrite := context.WithTimeout(connectionContext, 5*time.Second)
				writeError := wsjson.Write(writeContext, connection, messageEvent{Type: "message.created", Message: &message})
				cancelWrite()
				if writeError != nil {
					return
				}
				afterMessageID = message.ID
			}
		}
	}
}

func environment(name, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return value
}
