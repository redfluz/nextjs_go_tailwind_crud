package handler

import (
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"strconv"
	"strings"
)

func (handler *Handler) UpdateEmail(requestContext *gin.Context) {
	var input struct {
		Email           string `json:"email"`
		CurrentPassword string `json:"current_password"`
	}
	if requestContext.ShouldBindJSON(&input) != nil || !strings.Contains(input.Email, "@") {
		respondError(requestContext, 400, "Enter a valid email")
		return
	}
	user, err := handler.service.User(requestContext, userID(requestContext))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.CurrentPassword)) != nil {
		respondError(requestContext, 400, "Current password is incorrect")
		return
	}
	if err = handler.service.SaveEmail(requestContext, user.ID, input.Email); err != nil {
		respondError(requestContext, 400, "Email is already in use")
		return
	}
	handler.audit(requestContext, "updated", "updated account email", "User #"+strconv.FormatInt(user.ID, 10))
	requestContext.JSON(200, gin.H{"saved": true})
}

func (handler *Handler) UpdatePassword(requestContext *gin.Context) {
	var input struct {
		CurrentPassword string `json:"current_password"`
		Password        string `json:"password"`
		Confirmation    string `json:"password_confirmation"`
	}
	if requestContext.ShouldBindJSON(&input) != nil || len(input.Password) < 8 || input.Password != input.Confirmation {
		respondError(requestContext, 400, "Use at least 8 characters and make both new password fields match")
		return
	}
	user, err := handler.service.User(requestContext, userID(requestContext))
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.CurrentPassword)) != nil {
		respondError(requestContext, 400, "Current password is incorrect")
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(requestContext, 500, "Could not secure password")
		return
	}
	if err = handler.service.SavePassword(requestContext, user.ID, string(hashed)); err != nil {
		respondError(requestContext, 500, "Could not save password")
		return
	}
	handler.audit(requestContext, "updated", "changed account password", "User #"+strconv.FormatInt(user.ID, 10))
	requestContext.JSON(200, gin.H{"saved": true})
}
