package handler

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"nextjs-admin-go-tailwinds/go/internal/apps/session"
)

// setSessionCookie marks the session cookie Secure only when the request was
// served over HTTPS. Browsers such as Safari drop Secure cookies on plain
// HTTP, which silently breaks sign-in on local development.
func setSessionCookie(requestContext *gin.Context, value string, ttl int) {
	secure := requestContext.Request.TLS != nil || strings.EqualFold(requestContext.GetHeader("X-Forwarded-Proto"), "https")
	requestContext.SetCookie("admin_session", value, ttl, "/", "", secure, true)
}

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
	setSessionCookie(requestContext, value, int(ttl))
	_ = handler.service.Audit(requestContext, user.ID, user.Name, "signed in", "login", "", nil)
	requestContext.JSON(200, gin.H{"user": safeUser(user)})
}

func (handler *Handler) Logout(requestContext *gin.Context) {
	handler.audit(requestContext, "logout", "signed out", "")
	setSessionCookie(requestContext, "", -1)
	requestContext.Status(204)
}

func (handler *Handler) Me(requestContext *gin.Context) {
	user, err := handler.service.UserWithUnreadCount(requestContext, userID(requestContext))
	if err != nil {
		respondError(requestContext, 401, "Sign in again")
		return
	}
	nav, err := handler.service.Nav(requestContext, user.ID)
	if err != nil {
		nav = nil
	}
	requestContext.JSON(200, gin.H{"user": safeUser(user), "role": user.Role, "is_admin": user.IsAdmin, "nav": nav, "unread_count": user.UnreadCount})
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
