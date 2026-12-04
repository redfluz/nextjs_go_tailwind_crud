package handler

import (
	"github.com/gin-gonic/gin"
)

func (handler *Handler) Activity(requestContext *gin.Context) {
	items, err := handler.service.Activities(requestContext)
	if err != nil {
		respondError(requestContext, 500, "Could not load activity")
		return
	}
	requestContext.JSON(200, gin.H{"activities": items})
}
