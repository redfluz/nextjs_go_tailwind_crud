package handler

import (
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"nextjs-admin-go-tailwinds/go/internal/apps/session"
)

func (handler *Handler) Login(requestContext *gin.Context) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Remember bool   `json:"remember"`
	}
	if requestContext.ShouldBindJSON(&input) != nil {
		respondError(requestContext, 400, "Enter your email and password")
		return
	}
	input.Email = strings.TrimSpace(input.Email)
	user, err := handler.service.UserByEmail(requestContext, input.Email)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)) != nil {
		respondError(requestContext, 401, "Email or password is incorrect")
		return
	}
	ttl := int64(86400)
	if input.Remember {
		ttl = 30 * 86400
	}
	value := session.Sign(user.ID, time.Now().Add(time.Duration(ttl)*time.Second).Unix())
	requestContext.SetCookie("admin_session", value, int(ttl), "/", "", os.Getenv("NODE_ENV") == "production", true)
	_ = handler.service.Audit(requestContext, user.Name, "signed in", "login", "", nil)
	requestContext.JSON(200, gin.H{"user": safeUser(user)})
}

func (handler *Handler) Logout(requestContext *gin.Context) {
	handler.audit(requestContext, "logout", "signed out", "")
	requestContext.SetCookie("admin_session", "", -1, "/", "", os.Getenv("NODE_ENV") == "production", true)
	requestContext.Status(204)
}

func (handler *Handler) Me(requestContext *gin.Context) {
	user, err := handler.service.UserWithUnreadCount(requestContext, userID(requestContext))
	if err != nil {
		respondError(requestContext, 401, "Sign in again")
		return
	}
	requestContext.JSON(200, gin.H{"user": safeUser(user), "role": user.Role, "unread_count": user.UnreadCount})
}

func (handler *Handler) Auth() gin.HandlerFunc {
	return func(requestContext *gin.Context) {
		cookie, err := requestContext.Cookie("admin_session")
		if err != nil {
			respondError(requestContext, 401, "Sign in to continue")
			requestContext.Abort()
			return
		}
		id, ok := session.UserID(cookie)
		if !ok {
			respondError(requestContext, 401, "Your session expired. Sign in again")
			requestContext.Abort()
			return
		}
		requestContext.Set("user_id", id)
		requestContext.Next()
	}
}

func (handler *Handler) RequireUser() gin.HandlerFunc {
	return func(requestContext *gin.Context) {
		if _, err := handler.service.User(requestContext, userID(requestContext)); err != nil {
			respondError(requestContext, 401, "Sign in to continue")
			requestContext.Abort()
			return
		}
		requestContext.Next()
	}
}
