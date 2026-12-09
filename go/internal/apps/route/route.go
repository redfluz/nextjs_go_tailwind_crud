package route

import (
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"nextjs-admin-go-tailwinds/go/internal/apps/wire"
)

func Register(db *sqlx.DB) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	h := wire.API(db)
	api := router.Group("/api")
	api.POST("/auth/login", h.Login)
	protected := api.Group("")
	protected.Use(h.Auth())
	protected.POST("/auth/logout", h.Logout)
	protected.GET("/auth/me", h.Me)
	users := protected.Group("/users")
	users.GET("", h.PageAccess("/users", "read"), h.Users)
	users.GET("/export/pdf", h.PageAccess("/users", "read"), h.ExportUsersPDF)
	users.POST("", h.PageAccess("/users", "add"), h.SaveUser)
	users.PUT("/:id", h.PageAccess("/users", "update"), h.SaveUser)
	users.DELETE("/:id", h.PageAccess("/users", "remove"), h.DeleteUser)
	roles := protected.Group("/roles")
	roles.GET("", h.PageAccess("/roles", "read"), h.Roles)
	roles.POST("", h.PageAccess("/roles", "add"), h.SaveRole)
	roles.PUT("/:id", h.PageAccess("/roles", "update"), h.SaveRole)
	roles.DELETE("/:id", h.PageAccess("/roles", "remove"), h.DeleteRole)
	protected.GET("/pages/access", h.PageAccessInfo)
	pages := protected.Group("/pages")
	pages.GET("", h.PageAccess("/pages", "read"), h.Pages)
	pages.POST("", h.PageAccess("/pages", "add"), h.SavePage)
	pages.PUT("/:id", h.PageAccess("/pages", "update"), h.SavePage)
	pages.DELETE("/:id", h.PageAccess("/pages", "remove"), h.DeletePage)
	permission := protected.Group("/page-permissions")
	permission.GET("", h.PageAccess("/page-permissions", "read"), h.Permissions)
	permission.PUT("", h.PageAccess("/page-permissions", "update"), h.SavePermissions)
	protected.GET("/activity", h.PageAccess("/activity", "read"), h.Activity)
	messages := protected.Group("/messages")
	messages.Use(h.RequireUser())
	messages.GET("", h.Conversations)
	messages.GET("/:id", h.Conversation)
	messages.POST("/:id", h.SendMessage)
	messages.DELETE("/:id", h.DeleteMessage)
	protected.GET("/message-attachments/:id", h.RequireUser(), h.MessageAttachment)
	protected.DELETE("/conversations/:id", h.RequireUser(), h.DeleteConversation)
	protected.DELETE("/message-conversations/:id", h.RequireUser(), h.DeleteConversation)
	protected.PATCH("/profile/email", h.UpdateEmail)
	protected.PATCH("/profile/password", h.UpdatePassword)
	return router
}
