package handler

import (
	"github.com/gin-gonic/gin"
	"nextjs-admin-go-tailwinds/go/internal/models"
	"strconv"
)

func (handler *Handler) Permissions(requestContext *gin.Context) {
	rows, err := handler.service.Permissions(requestContext)
	if err != nil {
		respondError(requestContext, 500, "Could not load permissions")
		return
	}
	roles, err := handler.service.Roles(requestContext)
	if err != nil {
		respondError(requestContext, 500, "Could not load roles")
		return
	}
	pages, err := handler.service.Pages(requestContext)
	if err != nil {
		respondError(requestContext, 500, "Could not load pages")
		return
	}
	grid := make([]gin.H, 0, len(roles))
	for _, role := range roles {
		pageRows := make([]gin.H, 0, len(pages))
		for _, page := range pages {
			row := gin.H{"page_id": page.ID, "page_name": page.Name, "can_read": false, "can_add": false, "can_update": false, "can_remove": false}
			for _, permission := range rows {
				if permission.RoleID == role.ID && permission.PageID == page.ID {
					row["can_read"] = permission.CanRead
					row["can_add"] = permission.CanAdd
					row["can_update"] = permission.CanUpdate
					row["can_remove"] = permission.CanRemove
					break
				}
			}
			pageRows = append(pageRows, row)
		}
		grid = append(grid, gin.H{"role_id": role.ID, "role_name": role.Name, "pages": pageRows})
	}
	requestContext.JSON(200, gin.H{"grid": grid})
}

func (handler *Handler) SavePermissions(requestContext *gin.Context) {
	var input struct {
		RoleID int64                        `json:"role_id"`
		Pages  map[string]models.Permission `json:"pages"`
	}
	if requestContext.ShouldBindJSON(&input) != nil || input.RoleID == 0 {
		respondError(requestContext, 400, "Choose a role")
		return
	}
	rows := make(map[int64]models.Permission, len(input.Pages))
	for key, value := range input.Pages {
		id, err := strconv.ParseInt(key, 10, 64)
		if err != nil || id < 1 {
			respondError(requestContext, 400, "Invalid page permission")
			return
		}
		rows[id] = value
	}
	if err := handler.service.SavePermissions(requestContext, input.RoleID, rows); err != nil {
		respondError(requestContext, 500, "Could not save permissions")
		return
	}
	handler.audit(requestContext, "permissions", "updated role page permissions", "Role #"+strconv.FormatInt(input.RoleID, 10))
	requestContext.JSON(200, gin.H{"saved": true})
}
