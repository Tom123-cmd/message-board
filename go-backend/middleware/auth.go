package middleware

import (
	"net/http"

	"message-board/config"
	"message-board/database"

	"github.com/gin-gonic/gin"
)

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg := config.LoadConfig()
		userID, err := c.Cookie(cfg.SessionCookieName)
		if err != nil || userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录"})
			c.Abort()
			return
		}

		var id int64
		var username string
		var isAdmin, isActive bool

		err = database.DB.QueryRow(
			"SELECT id, username, is_admin, is_active FROM user WHERE id = ?",
			userID,
		).Scan(&id, &username, &isAdmin, &isActive)

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			c.Abort()
			return
		}

		if !isActive {
			c.JSON(http.StatusForbidden, gin.H{"error": "账户已被注销，请联系管理员"})
			c.Abort()
			return
		}

		c.Set("user_id", id)
		c.Set("username", username)
		c.Set("is_admin", isAdmin)
		c.Next()
	}
}

func AdminRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, exists := c.Get("is_admin")
		if !exists || !isAdmin.(bool) {
			c.JSON(http.StatusForbidden, gin.H{"error": "需要管理员权限"})
			c.Abort()
			return
		}
		c.Next()
	}
}
