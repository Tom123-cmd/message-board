package main

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"

	"message-board/config"
	"message-board/database"
	"message-board/handlers"
	"message-board/middleware"
	"message-board/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	if err := database.InitDB(cfg.DatabasePath); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer database.CloseDB()

	services.InitModerationService(cfg.ARK_API_KEY, cfg.ARK_Model, cfg.ARK_Base_URL)

	handlers.InitCaptcha()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Allow-Credentials", "true")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	r.GET("/", func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.File(filepath.Join("public", "index.html"))
	})

	r.Static("/public", filepath.Join("public"))

	api := r.Group("/api")
	{
		captcha := api.Group("/captcha")
		{
			captcha.POST("/gen", handlers.GenCaptcha)
			captcha.POST("/check", handlers.CheckCaptcha)
		}
	}

	auth := r.Group("/api/auth")
	{
		auth.POST("/register", middleware.HcaptchaRequired(), handlers.Register)
		auth.POST("/login", middleware.HcaptchaRequired(), handlers.Login)
		auth.POST("/logout", handlers.Logout)
		auth.GET("/me", middleware.AuthRequired(), handlers.GetCurrentUser)
	}

	users := r.Group("/api/users")
	users.Use(middleware.AuthRequired())
	{
		users.GET("", handlers.GetUsers)
		users.GET("/:user_id", handlers.GetUser)
		users.DELETE("/me", handlers.DeleteOwnAccount)
	}

	adminUsers := r.Group("/api/admin/users")
	adminUsers.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		adminUsers.GET("", handlers.AdminGetAllUsersWithIP)
		adminUsers.POST("", handlers.AdminCreateUser)
		adminUsers.PUT("/:user_id", handlers.AdminUpdateUser)
		adminUsers.DELETE("/:user_id", handlers.AdminDeleteUser)
		adminUsers.POST("/:user_id/deactivate", handlers.AdminDeactivateUser)
		adminUsers.POST("/:user_id/activate", handlers.AdminActivateUser)
		adminUsers.POST("/:user_id/ban-by-ip", handlers.AdminBanUserByIP)
	}

	messages := r.Group("/api/messages")
	messages.Use(middleware.AuthRequired())
	{
		messages.POST("", middleware.HcaptchaRequired(), handlers.SendMessage)
		messages.GET("/all", handlers.GetAllMessages)
		messages.GET("/public", handlers.GetPublicMessages)
		messages.GET("/received", handlers.GetReceivedMessages)
		messages.GET("/sent", handlers.GetSentMessages)
		messages.DELETE("/:message_id", handlers.DeleteMessage)
	}

	adminMessages := r.Group("/api/admin/messages")
	adminMessages.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		adminMessages.GET("", handlers.AdminGetAllMessages)
	}

	feedback := r.Group("/api/feedback")
	feedback.Use(middleware.AuthRequired())
	{
		feedback.POST("", middleware.HcaptchaRequired(), handlers.SubmitFeedback)
		feedback.GET("/my", handlers.GetMyFeedback)
		feedback.GET("/check", handlers.CheckFeedbackStatus)
		feedback.GET("/all", middleware.AdminRequired(), handlers.GetAllFeedbacks)
		feedback.GET("/pending", middleware.AdminRequired(), handlers.GetPendingFeedbacks)
		feedback.POST("/:feedback_id/accept", middleware.AdminRequired(), handlers.AcceptFeedback)
		feedback.POST("/:feedback_id/reject", middleware.AdminRequired(), handlers.RejectFeedback)
	}

	comments := r.Group("/api/comments")
	comments.Use(middleware.AuthRequired())
	{
		comments.POST("", handlers.SubmitComment)
		comments.GET("/message/:message_id", handlers.GetCommentsByMessage)
	}

	likes := r.Group("/api/likes")
	likes.Use(middleware.AuthRequired())
	{
		likes.POST("", handlers.ToggleLikeDislike)
		likes.GET("/stats/:message_id", handlers.GetLikeDislikeStats)
		likes.GET("/status/:message_id", handlers.GetUserLikeDislikeStatus)
	}

	announcements := r.Group("/api/announcements")
	announcements.Use(middleware.AuthRequired())
	{
		announcements.GET("/unread", handlers.GetUnreadAnnouncements)
		announcements.POST("/:announcement_id/read", handlers.MarkAnnouncementAsRead)
	}

	adminAnnouncements := r.Group("/api/admin/announcements")
	adminAnnouncements.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		adminAnnouncements.POST("/", handlers.CreateAnnouncement)
		adminAnnouncements.GET("/", handlers.GetAllAnnouncements)
		adminAnnouncements.DELETE("/:announcement_id", handlers.DeleteAnnouncement)
	}

	notifications := r.Group("/api/notifications")
	notifications.Use(middleware.AuthRequired())
	{
		notifications.GET("/pending", handlers.GetPendingNotifications)
		notifications.POST("/:notification_id/watch", handlers.MarkNotificationWatched)
	}

	adminNotifications := r.Group("/api/admin/notifications")
	adminNotifications.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		adminNotifications.POST("/", handlers.AdminCreateNotification)
		adminNotifications.GET("/", handlers.AdminGetAllNotifications)
		adminNotifications.DELETE("/:notification_id", handlers.AdminDeleteNotification)
	}

	r.NoRoute(func(c *gin.Context) {
		c.File(filepath.Join("public", c.Request.URL.Path))
	})

	log.Printf("服务器启动在 http://0.0.0.0:%d", cfg.Port)
	if err := r.Run(fmt.Sprintf("0.0.0.0:%d", cfg.Port)); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
