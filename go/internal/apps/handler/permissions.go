package handler

import (
	"github.com/gin-gonic/gin"
	"nextjs-admin-go-tailwinds/go/internal/models"
	"strconv"
	"strings"
)

func (handler *Handler) PageAccessInfo(requestContext *gin.Context) {
	routePath := strings.TrimSpace(requestContext.Query("route"))
	if routePath == "" {
		respondError(requestContext, 400, "Provide a route")
		return
	}
	actor, err := handler.service.User(requestContext, userID(requestContext))
	if err != nil {
		respondError(requestContext, 401, "Sign in to continue")
		return
	}
	if actor.IsAdmin {
		requestContext.JSON(200, gin.H{"route_path": routePath, "can_read": true, "can_add": true, "can_update": true, "can_remove": true})
		return
	}
	access, err := handler.service.PageAccess(requestContext, actor.ID, routePath)
	if err != nil || !access.CanRead {
		respondError(requestContext, 403, "Your role cannot read this page")
		return
	}
	requestContext.JSON(200, access)
}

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

	actor, err := handler.service.User(requestContext, userID(requestContext))
	if err != nil {
		respondError(requestContext, 401, "Sign in to continue")
		return
	}
	targetRole, err := handler.service.Role(requestContext, input.RoleID)
	if err != nil {
		respondError(requestContext, 404, "Role not found")
		return
	}

	if targetRole.IsAdmin && !actor.IsAdmin {
		respondError(requestContext, 403, "Only administrators can change an administrator role")
		return
	}

	if !actor.IsAdmin {
		allPerms, err := handler.service.Permissions(requestContext)
		if err != nil {
			respondError(requestContext, 500, "Could not load permissions")
			return
		}

		find := func(roleID, pageID int64) *models.Permission {
			for i := range allPerms {
				if allPerms[i].RoleID == roleID && allPerms[i].PageID == pageID {
					return &allPerms[i]
				}
			}
			return nil
		}
		value := func(perm *models.Permission, flag string) bool {
			if perm == nil {
				return false
			}
			switch flag {
			case "can_read":
				return perm.CanRead
			case "can_add":
				return perm.CanAdd
			case "can_update":
				return perm.CanUpdate
			default:
				return perm.CanRemove
			}
		}

		for pageID, actions := range rows {
			own := find(actor.RoleID, pageID)
			existing := find(input.RoleID, pageID)
			wanted := map[string]bool{
				"can_read":   actions.CanRead,
				"can_add":    actions.CanAdd,
				"can_update": actions.CanUpdate,
				"can_remove": actions.CanRemove,
			}
			for flag, want := range wanted {
				if want && !value(existing, flag) && !value(own, flag) {
					respondError(requestContext, 403, "You cannot grant permissions you do not have")
					return
				}
			}
		}
	}
	if err := handler.service.SavePermissions(requestContext, input.RoleID, rows); err != nil {
		respondError(requestContext, 500, "Could not save permissions")
		return
	}
	handler.audit(requestContext, "permissions", "updated role page permissions", "Role #"+strconv.FormatInt(input.RoleID, 10))
	requestContext.JSON(200, gin.H{"saved": true})
}
