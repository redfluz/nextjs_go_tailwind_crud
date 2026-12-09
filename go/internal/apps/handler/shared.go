package handler

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"nextjs-admin-go-tailwinds/go/internal/models"
	"strconv"
)

func respondError(requestContext *gin.Context, status int, message string) {
	requestContext.JSON(status, gin.H{"error": message})
}

func parseID(requestContext *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(requestContext.Param("id"), 10, 64)
	return id, err == nil && id > 0
}

func userID(requestContext *gin.Context) int64 {
	id, _ := requestContext.Get("user_id")
	value, _ := id.(int64)
	return value
}

func safeUser(user models.User) models.User { user.Password = ""; return user }

func (handler *Handler) audit(requestContext *gin.Context, event, description, subject string) {
	actor, err := handler.service.User(requestContext, userID(requestContext))
	if err == nil {
		_ = handler.service.Audit(requestContext, actor.ID, actor.Name, description, event, subject, nil)
	}
}

func (handler *Handler) PageAccess(path, action string) gin.HandlerFunc {
	return func(requestContext *gin.Context) {
		if userID(requestContext) == 0 {
			respondError(requestContext, 401, "Sign in to continue")
			requestContext.Abort()
			return
		}
		if actor, err := handler.service.User(requestContext, userID(requestContext)); err == nil && actor.IsAdmin {
			requestContext.Next()
			return
		}
		allowed, err := handler.service.HasPageAccess(requestContext, userID(requestContext), path, action)
		if err != nil || !allowed {
			respondError(requestContext, 403, "Your role does not have permission for this action")
			requestContext.Abort()
			return
		}
		requestContext.Next()
	}
}

func AuditChanges(oldValue, newValue any) map[string]any {
	before, _ := json.Marshal(oldValue)
	after, _ := json.Marshal(newValue)
	var oldMap, newMap map[string]any
	_ = json.Unmarshal(before, &oldMap)
	_ = json.Unmarshal(after, &newMap)
	changes := map[string]any{}
	for key, value := range newMap {
		if key == "password" {
			continue
		}
		if fmt.Sprint(value) != fmt.Sprint(oldMap[key]) {
			changes[key] = gin.H{"old": oldMap[key], "new": value}
		}
	}
	return changes
}
