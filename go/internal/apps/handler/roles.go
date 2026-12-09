package handler

import (
	"github.com/gin-gonic/gin"
	"nextjs-admin-go-tailwinds/go/internal/models"
	"strconv"
	"strings"
)

func (handler *Handler) Roles(requestContext *gin.Context) {
	items, err := handler.service.Roles(requestContext)
	if err != nil {
		respondError(requestContext, 500, "Could not load roles")
		return
	}
	requestContext.JSON(200, items)
}

func (handler *Handler) SaveRole(requestContext *gin.Context) {
	var item models.Role
	if requestContext.ShouldBindJSON(&item) != nil || strings.TrimSpace(item.Name) == "" || len(item.Name) > 40 {
		respondError(requestContext, 400, "Role name must be 1–40 characters")
		return
	}
	item.Name = strings.TrimSpace(item.Name)
	if item.ID == 0 && requestContext.Param("id") != "" {
		item.ID, _ = strconv.ParseInt(requestContext.Param("id"), 10, 64)
	}
	isNew := item.ID == 0

	actor, err := handler.service.User(requestContext, userID(requestContext))
	if err != nil {
		respondError(requestContext, 401, "Sign in to continue")
		return
	}

	var existing models.Role
	if !isNew {
		existing, err = handler.service.Role(requestContext, item.ID)
		if err != nil {
			respondError(requestContext, 404, "Role not found")
			return
		}
	}

	if !actor.IsAdmin && (item.IsAdmin || existing.IsAdmin) {
		respondError(requestContext, 403, "Only administrators can manage administrator roles")
		return
	}

	if existing.IsAdmin && !item.IsAdmin {
		hasAnother, err := handler.service.HasAnotherAdminRole(requestContext, item.ID)
		if err != nil {
			respondError(requestContext, 500, "Could not check administrator roles")
			return
		}
		if !hasAnother {
			respondError(requestContext, 400, "You cannot remove the last administrator role")
			return
		}
	}

	if err := handler.service.SaveRole(requestContext, &item); err != nil {
		respondError(requestContext, 400, "Could not save role; names must be unique")
		return
	}
	event := "updated"
	if isNew {
		event = "created"
	}
	handler.audit(requestContext, event, event+" role "+item.Name, "Role #"+strconv.FormatInt(item.ID, 10))
	requestContext.JSON(200, item)
}

func (handler *Handler) DeleteRole(requestContext *gin.Context) {
	id, ok := parseID(requestContext)
	if !ok {
		respondError(requestContext, 400, "Invalid role id")
		return
	}

	role, err := handler.service.Role(requestContext, id)
	if err != nil {
		respondError(requestContext, 404, "Role not found")
		return
	}
	if role.IsAdmin {
		respondError(requestContext, 400, "You cannot delete an administrator role")
		return
	}
	assigned, err := handler.service.RoleHasUsers(requestContext, id)
	if err != nil {
		respondError(requestContext, 500, "Could not check role assignments")
		return
	}
	if assigned {
		respondError(requestContext, 400, "You cannot delete a role that is assigned to users")
		return
	}

	if err := handler.service.DeleteRole(requestContext, id); err != nil {
		respondError(requestContext, 500, "Could not delete role")
		return
	}
	handler.audit(requestContext, "deleted", "deleted a role", "Role #"+strconv.FormatInt(id, 10))
	requestContext.Status(204)
}
