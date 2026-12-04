package handler

import (
	"github.com/gin-gonic/gin"
	"nextjs-admin-go-tailwinds/go/internal/models"
	"strconv"
	"strings"
)

func (handler *Handler) Pages(requestContext *gin.Context) {
	items, err := handler.service.Pages(requestContext)
	if err != nil {
		respondError(requestContext, 500, "Could not load pages")
		return
	}
	requestContext.JSON(200, items)
}

func (handler *Handler) SavePage(requestContext *gin.Context) {
	var item models.Page
	if requestContext.ShouldBindJSON(&item) != nil || strings.TrimSpace(item.Name) == "" || !strings.HasPrefix(item.RoutePath, "/") {
		respondError(requestContext, 400, "Provide a name and an app path starting with /")
		return
	}
	item.Name = strings.TrimSpace(item.Name)
	if item.ID == 0 && requestContext.Param("id") != "" {
		item.ID, _ = strconv.ParseInt(requestContext.Param("id"), 10, 64)
	}
	isNew := item.ID == 0
	if item.Icon == "" {
		item.Icon = "layout-list"
	}
	if err := handler.service.SavePage(requestContext, &item); err != nil {
		respondError(requestContext, 400, "Could not save page; the path may already be in use")
		return
	}
	event := "updated"
	if isNew {
		event = "created"
	}
	handler.audit(requestContext, event, event+" page "+item.Name, "Page #"+strconv.FormatInt(item.ID, 10))
	requestContext.JSON(200, item)
}

func (handler *Handler) DeletePage(requestContext *gin.Context) {
	id, ok := parseID(requestContext)
	if !ok {
		respondError(requestContext, 400, "Invalid page id")
		return
	}
	if err := handler.service.DeletePage(requestContext, id); err != nil {
		respondError(requestContext, 500, "Could not delete page")
		return
	}
	handler.audit(requestContext, "deleted", "deleted a page", "Page #"+strconv.FormatInt(id, 10))
	requestContext.Status(204)
}
