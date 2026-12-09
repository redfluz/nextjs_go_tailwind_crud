package handler

import (
	"github.com/gin-gonic/gin"
)

func (handler *Handler) Activity(requestContext *gin.Context) {
	actor, err := handler.service.User(requestContext, userID(requestContext))
	if err != nil {
		respondError(requestContext, 401, "Sign in to continue")
		return
	}

	items, err := handler.service.Activities(requestContext, actor.ID, actor.IsAdmin)
	if err != nil {
		respondError(requestContext, 500, "Could not load activity")
		return
	}
	requestContext.JSON(200, gin.H{"activities": items})
}
