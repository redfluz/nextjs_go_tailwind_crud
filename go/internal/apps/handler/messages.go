package handler

import (
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"strings"
)

func (handler *Handler) Conversations(requestContext *gin.Context) {
	id := userID(requestContext)
	recent, err := handler.service.Conversations(requestContext, id)
	if err != nil {
		respondError(requestContext, 500, "Could not load conversations")
		return
	}
	all, err := handler.service.Users(requestContext)
	if err != nil {
		respondError(requestContext, 500, "Could not load people")
		return
	}
	unread, _ := handler.service.UnreadCount(requestContext, id)
	requestContext.JSON(200, gin.H{"recent_users": recent, "all_users": all, "unread_count": unread})
}

func (handler *Handler) Conversation(requestContext *gin.Context) {
	contact, ok := parseID(requestContext)
	if !ok {
		respondError(requestContext, 400, "Invalid contact")
		return
	}
	user, err := handler.service.User(requestContext, contact)
	if err != nil {
		respondError(requestContext, 404, "User not found")
		return
	}
	_ = handler.service.MarkRead(requestContext, userID(requestContext), contact)
	items, err := handler.service.Messages(requestContext, userID(requestContext), contact)
	if err != nil {
		respondError(requestContext, 500, "Could not load messages")
		return
	}
	requestContext.JSON(200, gin.H{"contact": safeUser(user), "messages": items})
}

func (handler *Handler) SendMessage(requestContext *gin.Context) {
	to, ok := parseID(requestContext)
	if !ok {
		respondError(requestContext, 400, "Invalid contact")
		return
	}
	var input struct {
		Message string `json:"message"`
	}
	var attachmentPath, attachmentType, originalName *string
	if strings.HasPrefix(requestContext.GetHeader("Content-Type"), "multipart/form-data") {
		requestContext.Request.Body = http.MaxBytesReader(requestContext.Writer, requestContext.Request.Body, maxMessageAttachmentBytes+(1<<20))
		if err := requestContext.Request.ParseMultipartForm(maxMessageAttachmentBytes + (1 << 20)); err != nil {
			respondError(requestContext, http.StatusBadRequest, "Could not read the uploaded message")
			return
		}
		input.Message = requestContext.PostForm("message")
		fileHeader, fileError := requestContext.FormFile("attachment")
		if fileError == nil {
			storedName, kind, safeOriginalName, saveError := saveMessageAttachment(fileHeader)
			if saveError != nil {
				respondError(requestContext, http.StatusBadRequest, saveError.Error())
				return
			}
			attachmentPath = &storedName
			attachmentType = &kind
			originalName = &safeOriginalName
		} else if !errors.Is(fileError, http.ErrMissingFile) {
			respondError(requestContext, http.StatusBadRequest, "Could not read the attachment")
			return
		}
		if requestContext.Request.MultipartForm != nil {
			defer requestContext.Request.MultipartForm.RemoveAll()
		}
	} else if requestContext.ShouldBindJSON(&input) != nil {
		respondError(requestContext, http.StatusBadRequest, "Write a message or attach a file")
		return
	}
	input.Message = strings.TrimSpace(input.Message)
	if (input.Message == "" && attachmentPath == nil) || len(input.Message) > 10000 {
		removeMessageAttachment(attachmentPath)
		respondError(requestContext, 400, "Write a message (up to 10,000 characters)")
		return
	}
	item, err := handler.service.SendMessage(requestContext, userID(requestContext), to, input.Message, attachmentPath, attachmentType, originalName)
	if err != nil {
		removeMessageAttachment(attachmentPath)
		respondError(requestContext, 500, "Could not send message")
		return
	}
	handler.audit(requestContext, "created", "sent a direct message", "Message #"+strconv.FormatInt(item.ID, 10))
	requestContext.JSON(201, item)
}

func (handler *Handler) DeleteMessage(requestContext *gin.Context) {
	id, ok := parseID(requestContext)
	if !ok {
		respondError(requestContext, 400, "Invalid message id")
		return
	}
	item, lookupError := handler.service.Message(requestContext, id)
	if lookupError != nil || (item.SenderID != userID(requestContext) && item.ReceiverID != userID(requestContext)) {
		respondError(requestContext, 404, "Message not found")
		return
	}
	if err := handler.service.DeleteMessage(requestContext, userID(requestContext), id); err != nil {
		respondError(requestContext, 500, "Could not delete message")
		return
	}
	removeMessageAttachment(item.Attachment)
	handler.audit(requestContext, "deleted", "deleted a direct message", "Message #"+strconv.FormatInt(id, 10))
	requestContext.Status(204)
}

func (handler *Handler) DeleteConversation(requestContext *gin.Context) {
	contactID, ok := parseID(requestContext)
	if !ok {
		respondError(requestContext, 400, "Invalid contact id")
		return
	}
	items, err := handler.service.Messages(requestContext, userID(requestContext), contactID)
	if err != nil {
		respondError(requestContext, 500, "Could not load conversation")
		return
	}
	if err := handler.service.DeleteConversation(requestContext, userID(requestContext), contactID); err != nil {
		respondError(requestContext, 500, "Could not delete conversation")
		return
	}
	for _, item := range items {
		removeMessageAttachment(item.Attachment)
	}
	handler.audit(requestContext, "deleted", "deleted a conversation", "Conversation with user #"+strconv.FormatInt(contactID, 10))
	requestContext.Status(204)
}
