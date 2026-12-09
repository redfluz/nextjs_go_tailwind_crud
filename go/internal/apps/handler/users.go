package handler

import (
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"nextjs-admin-go-tailwinds/go/internal/models"
	"strconv"
	"strings"
)

func (handler *Handler) Users(requestContext *gin.Context) {
	items, err := handler.service.Users(requestContext)
	if err != nil {
		respondError(requestContext, 500, "Could not load users")
		return
	}
	requestContext.JSON(200, items)
}

func (handler *Handler) SaveUser(requestContext *gin.Context) {
	var input struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if requestContext.ShouldBindJSON(&input) != nil || strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Email) == "" {
		respondError(requestContext, 400, "Name and email are required")
		return
	}
	if pathID := requestContext.Param("id"); pathID != "" {
		input.ID, _ = strconv.ParseInt(pathID, 10, 64)
	}
	if strings.TrimSpace(input.Role) == "" {
		input.Role = "viewer"
	}
	if input.ID == 0 && len(input.Password) < 8 {
		respondError(requestContext, 400, "Password must contain at least 8 characters")
		return
	}
	if input.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
		if err != nil {
			respondError(requestContext, 500, "Could not secure password")
			return
		}
		input.Password = string(hashed)
	}
	if input.Role != "" {
		roles, err := handler.service.Roles(requestContext)
		if err != nil {
			respondError(requestContext, 500, "Could not verify the selected role")
			return
		}
		found := false
		for _, role := range roles {
			if role.Name == input.Role {
				found = true
				break
			}
		}
		if !found {
			respondError(requestContext, 400, "Selected role does not exist")
			return
		}
	}
	item := models.User{ID: input.ID, Name: strings.TrimSpace(input.Name), Email: strings.TrimSpace(input.Email), Password: input.Password}
	if err := handler.service.SaveUser(requestContext, &item, input.Role); err != nil {
		respondError(requestContext, 400, "Could not save user; check that the email is unique and the selected role exists")
		return
	}
	actor, _ := handler.service.User(requestContext, userID(requestContext))
	event := "created"
	if input.ID > 0 {
		event = "updated"
	}
	_ = handler.service.Audit(requestContext, actor.ID, actor.Name, event+" user "+item.Name, event, "User #"+strconv.FormatInt(item.ID, 10), nil)
	saved, err := handler.service.User(requestContext, item.ID)
	if err != nil {
		respondError(requestContext, 500, "User saved but could not be reloaded")
		return
	}
	requestContext.JSON(http.StatusOK, safeUser(saved))
}

func (handler *Handler) DeleteUser(requestContext *gin.Context) {
	id, ok := parseID(requestContext)
	if !ok {
		respondError(requestContext, 400, "Invalid user id")
		return
	}
	if id == userID(requestContext) {
		respondError(requestContext, 400, "You cannot delete the account you are signed in with")
		return
	}
	item, err := handler.service.User(requestContext, id)
	if err != nil {
		respondError(requestContext, 404, "User not found")
		return
	}
	if err := handler.service.DeleteUser(requestContext, id); err != nil {
		respondError(requestContext, 500, "Could not delete user")
		return
	}
	actor, _ := handler.service.User(requestContext, userID(requestContext))
	_ = handler.service.Audit(requestContext, actor.ID, actor.Name, "deleted user "+item.Name, "deleted", "User #"+strconv.FormatInt(id, 10), nil)
	requestContext.Status(204)
}
