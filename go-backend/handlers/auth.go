package handlers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"message-board/config"
	"message-board/database"
	"message-board/models"
	"message-board/utils"

	"github.com/gin-gonic/gin"
)

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	DeviceID string `json:"device_id"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名和密码不能为空"})
		return
	}

	if len(req.Username) < 3 || len(req.Password) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名和密码至少3个字符"})
		return
	}

	var existingID int64
	err := database.DB.QueryRow("SELECT id FROM user WHERE username = ?", req.Username).Scan(&existingID)
	if err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名已存在"})
		return
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
		return
	}

	result, err := database.DB.Exec(
		"INSERT INTO user (username, password, device_id) VALUES (?, ?, ?)",
		req.Username, hashedPassword, req.DeviceID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败"})
		return
	}

	userID, _ := result.LastInsertId()

	c.SetCookie(config.LoadConfig().SessionCookieName, strconv.FormatInt(userID, 10), 86400, "/", "", false, true)

	user := models.User{
		ID:        userID,
		Username:  req.Username,
		IsAdmin:   false,
		IsActive:  true,
		CreatedAt: time.Now(),
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "注册成功",
		"user":    user,
	})
}

func getClientIP(c *gin.Context) string {
	ip := c.ClientIP()
	if ip == "::1" || ip == "127.0.0.1" {
		ip = "127.0.0.1"
	}
	return ip
}

func isIPBanned(ip string) bool {
	var count int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM banned_ips WHERE ip_address = ?", ip).Scan(&count)
	return err == nil && count > 0
}

func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名和密码不能为空"})
		return
	}

	clientIP := getClientIP(c)

	if isIPBanned(clientIP) {
		c.JSON(http.StatusForbidden, gin.H{"error": "您的IP地址已被封禁，无法登录"})
		return
	}

	var user models.User
	err := database.DB.QueryRow(
		"SELECT id, username, password, is_admin, is_active, created_at FROM user WHERE username = ?",
		req.Username,
	).Scan(&user.ID, &user.Username, &user.Password, &user.IsAdmin, &user.IsActive, &user.CreatedAt)

	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	if !utils.CheckPasswordHash(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	if !user.IsActive {
		c.JSON(http.StatusForbidden, gin.H{"error": "账户已被注销，请联系管理员"})
		return
	}

	c.SetCookie(config.LoadConfig().SessionCookieName, strconv.FormatInt(user.ID, 10), 86400, "/", "", false, true)

	_, err = database.DB.Exec(
		"INSERT INTO user_login_log (user_id, ip_address) VALUES (?, ?)",
		user.ID, clientIP,
	)
	if err != nil {
		log.Printf("Failed to log login attempt: %v", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "登录成功",
		"user": models.User{
			ID:        user.ID,
			Username:  user.Username,
			IsAdmin:   user.IsAdmin,
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
		},
	})
}

func Logout(c *gin.Context) {
	c.SetCookie(config.LoadConfig().SessionCookieName, "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "退出登录成功"})
}

func GetCurrentUser(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var user models.User
	err := database.DB.QueryRow(
		"SELECT id, username, is_admin, is_active, created_at FROM user WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Username, &user.IsAdmin, &user.IsActive, &user.CreatedAt)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user,
	})
}
