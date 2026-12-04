package handler

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"nextjs-admin-go-tailwinds/go/internal/apps/config"
)

const maxMessageAttachmentBytes int64 = 10 << 20

func saveMessageAttachment(fileHeader *multipart.FileHeader) (string, string, string, error) {
	extension := strings.ToLower(filepath.Ext(filepath.Base(fileHeader.Filename)))
	imageExtensions := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	documentExtensions := map[string]bool{".pdf": true, ".doc": true, ".docx": true, ".xls": true, ".xlsx": true, ".zip": true}
	kind := "document"
	if imageExtensions[extension] {
		kind = "image"
	} else if !documentExtensions[extension] {
		return "", "", "", fmt.Errorf("Use an image, PDF, Office document, or ZIP file")
	}
	if fileHeader.Size > maxMessageAttachmentBytes {
		return "", "", "", fmt.Errorf("Attachments must be 10 MB or smaller")
	}

	source, err := fileHeader.Open()
	if err != nil {
		return "", "", "", fmt.Errorf("Could not open the attachment")
	}
	defer source.Close()

	var randomName [16]byte
	if _, err := rand.Read(randomName[:]); err != nil {
		return "", "", "", fmt.Errorf("Could not prepare the attachment")
	}
	storedName := hex.EncodeToString(randomName[:]) + extension
	directory := config.Get("MESSAGE_UPLOAD_DIR", filepath.Join("storage", "messages"))
	if err := os.MkdirAll(directory, 0750); err != nil {
		return "", "", "", fmt.Errorf("Could not prepare message storage")
	}
	destination, err := os.OpenFile(filepath.Join(directory, storedName), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", "", "", fmt.Errorf("Could not save the attachment")
	}
	defer destination.Close()
	written, err := io.Copy(destination, io.LimitReader(source, maxMessageAttachmentBytes+1))
	if err != nil || written > maxMessageAttachmentBytes {
		_ = os.Remove(filepath.Join(directory, storedName))
		return "", "", "", fmt.Errorf("Attachment could not be saved or exceeds 10 MB")
	}

	originalName := filepath.Base(fileHeader.Filename)
	if originalName == "." || originalName == string(filepath.Separator) {
		originalName = "attachment" + extension
	}
	return storedName, kind, originalName, nil
}

func removeMessageAttachment(storedName *string) {
	if storedName == nil || *storedName == "" {
		return
	}
	filePath := filepath.Join(config.Get("MESSAGE_UPLOAD_DIR", filepath.Join("storage", "messages")), filepath.Base(*storedName))
	if err := os.Remove(filePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return
	}
}

func (handler *Handler) MessageAttachment(requestContext *gin.Context) {
	messageID, ok := parseID(requestContext)
	if !ok {
		requestContext.Status(http.StatusNotFound)
		return
	}
	item, err := handler.service.Message(requestContext, messageID)
	currentUserID := userID(requestContext)
	if err != nil || item.Attachment == nil || (item.SenderID != currentUserID && item.ReceiverID != currentUserID) {
		requestContext.Status(http.StatusNotFound)
		return
	}
	storedName := filepath.Base(*item.Attachment)
	filePath := filepath.Join(config.Get("MESSAGE_UPLOAD_DIR", filepath.Join("storage", "messages")), storedName)
	file, err := os.Open(filePath)
	if err != nil {
		requestContext.Status(http.StatusNotFound)
		return
	}
	defer file.Close()

	contentType := mime.TypeByExtension(filepath.Ext(storedName))
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	originalName := "attachment"
	if item.OriginalName != nil && *item.OriginalName != "" {
		originalName = filepath.Base(*item.OriginalName)
	}
	requestContext.Header("Content-Type", contentType)
	requestContext.Header("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": originalName}))
	requestContext.Header("X-Content-Type-Options", "nosniff")
	fileInfo, err := file.Stat()
	if err != nil {
		requestContext.Status(http.StatusNotFound)
		return
	}
	http.ServeContent(requestContext.Writer, requestContext.Request, originalName, fileInfo.ModTime(), file)
}
