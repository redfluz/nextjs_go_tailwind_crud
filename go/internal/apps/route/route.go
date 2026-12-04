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
	users.Use(h.PageAccess("/users", "read"))
	users.GET("", h.Users)
	users.POST("", h.PageAccess("/users", "add"), h.SaveUser)
	users.PUT("/:id", h.PageAccess("/users", "update"), h.SaveUser)
	users.DELETE("/:id", h.PageAccess("/users", "remove"), h.DeleteUser)
	roles := protected.Group("/roles")
	roles.Use(h.PageAccess("/roles", "read"))
	roles.GET("", h.Roles)
	roles.POST("", h.PageAccess("/roles", "add"), h.SaveRole)
	roles.PUT("/:id", h.PageAccess("/roles", "update"), h.SaveRole)
	roles.DELETE("/:id", h.PageAccess("/roles", "remove"), h.DeleteRole)
	pages := protected.Group("/pages")
	pages.Use(h.PageAccess("/pages", "read"))
	pages.GET("", h.Pages)
	pages.POST("", h.PageAccess("/pages", "add"), h.SavePage)
	pages.PUT("/:id", h.PageAccess("/pages", "update"), h.SavePage)
	pages.DELETE("/:id", h.PageAccess("/pages", "remove"), h.DeletePage)
	permission := protected.Group("/page-permissions")
	permission.Use(h.PageAccess("/page-permissions", "read"))
	permission.GET("", h.Permissions)
	permission.PUT("", h.PageAccess("/page-permissions", "update"), h.SavePermissions)
	protected.GET("/activity", h.PageAccess("/activity", "read"), h.Activity)
	protected.GET("/messages", h.Conversations)
	protected.GET("/messages/:id", h.Conversation)
	protected.GET("/message-attachments/:id", h.MessageAttachment)
	protected.POST("/messages/:id", h.SendMessage)
	protected.DELETE("/messages/:id", h.DeleteMessage)
	protected.DELETE("/conversations/:id", h.DeleteConversation)
	protected.DELETE("/message-conversations/:id", h.DeleteConversation)
	protected.PATCH("/profile/email", h.UpdateEmail)
	protected.PATCH("/profile/password", h.UpdatePassword)
	return router
}
