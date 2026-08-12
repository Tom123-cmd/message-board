package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"message-board/database"
	"message-board/models"
	"message-board/utils"

	"github.com/gin-gonic/gin"
)

func GetUsers(c *gin.Context) {
	userID := c.GetInt64("user_id")
	isAdmin, _ := c.Get("is_admin")

	var rows *sql.Rows
	var err error

	if isAdmin.(bool) {
		rows, err = database.DB.Query(
			"SELECT id, username, is_admin, is_active, created_at FROM user WHERE id != ?",
			userID,
		)
	} else {
		rows, err = database.DB.Query(
			"SELECT id, username, is_admin, is_active, created_at FROM user WHERE id != ? AND is_active = 1",
			userID,
		)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败"})
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.IsAdmin, &user.IsActive, &user.CreatedAt); err != nil {
			continue
		}
		users = append(users, user)
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
	})
}

func GetUser(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	var user models.User
	err = database.DB.QueryRow(
		"SELECT id, username, is_admin, created_at FROM user WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Username, &user.IsAdmin, &user.CreatedAt)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": user,
	})
}

func AdminGetAllUsers(c *gin.Context) {
	rows, err := database.DB.Query(
		"SELECT id, username, is_admin, is_active, created_at FROM user",
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败"})
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.IsAdmin, &user.IsActive, &user.CreatedAt); err != nil {
			continue
		}
		users = append(users, user)
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
	})
}

type UpdateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	IsActive *bool  `json:"is_active"`
}

func AdminUpdateUser(c *gin.Context) {
	userIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	sessionUserID := c.GetInt64("user_id")
	if targetUserID == sessionUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能修改自己的账户"})
		return
	}

	var existingID int64
	err = database.DB.QueryRow("SELECT id FROM user WHERE id = ?", targetUserID).Scan(&existingID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}

	if req.Username != "" {
		if len(req.Username) < 3 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名至少3个字符"})
			return
		}
		var existingUsername int64
		err = database.DB.QueryRow(
			"SELECT id FROM user WHERE username = ? AND id != ?",
			req.Username, targetUserID,
		).Scan(&existingUsername)
		if err == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "用户名已存在"})
			return
		}
		_, err = database.DB.Exec("UPDATE user SET username = ? WHERE id = ?", req.Username, targetUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新用户名失败"})
			return
		}
	}

	if req.Password != "" {
		if len(req.Password) < 3 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "密码至少3个字符"})
			return
		}
		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
			return
		}
		_, err = database.DB.Exec("UPDATE user SET password = ? WHERE id = ?", hashedPassword, targetUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新密码失败"})
			return
		}
	}

	if req.IsActive != nil {
		_, err = database.DB.Exec("UPDATE user SET is_active = ? WHERE id = ?", *req.IsActive, targetUserID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新用户状态失败"})
			return
		}
	}

	var user models.User
	database.DB.QueryRow(
		"SELECT id, username, is_admin, is_active, created_at FROM user WHERE id = ?",
		targetUserID,
	).Scan(&user.ID, &user.Username, &user.IsAdmin, &user.IsActive, &user.CreatedAt)

	c.JSON(http.StatusOK, gin.H{
		"message": "用户更新成功",
		"user":    user,
	})
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func AdminCreateUser(c *gin.Context) {
	var req CreateUserRequest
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
		"INSERT INTO user (username, password) VALUES (?, ?)",
		req.Username, hashedPassword,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建用户失败"})
		return
	}

	userID, _ := result.LastInsertId()

	var user models.User
	database.DB.QueryRow(
		"SELECT id, username, is_admin, is_active, created_at FROM user WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Username, &user.IsAdmin, &user.IsActive, &user.CreatedAt)

	c.JSON(http.StatusOK, gin.H{
		"message": "用户创建成功",
		"user":    user,
	})
}

func AdminDeleteUser(c *gin.Context) {
	userIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	sessionUserID := c.GetInt64("user_id")
	if targetUserID == sessionUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能注销自己的账户"})
		return
	}

	var isAdmin bool
	err = database.DB.QueryRow("SELECT is_admin FROM user WHERE id = ?", targetUserID).Scan(&isAdmin)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if isAdmin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能注销管理员账户"})
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "事务启动失败"})
		return
	}

	tx.Exec("DELETE FROM comment WHERE user_id = ? OR message_id IN (SELECT id FROM message WHERE sender_id = ? OR receiver_id = ?)", targetUserID, targetUserID, targetUserID)
	tx.Exec("DELETE FROM like_dislike WHERE user_id = ? OR message_id IN (SELECT id FROM message WHERE sender_id = ? OR receiver_id = ?)", targetUserID, targetUserID, targetUserID)
	tx.Exec("DELETE FROM user_login_log WHERE user_id = ?", targetUserID)
	tx.Exec("DELETE FROM user_announcement_read WHERE user_id = ?", targetUserID)
	tx.Exec("DELETE FROM user_notification WHERE user_id = ?", targetUserID)
	tx.Exec("DELETE FROM message WHERE sender_id = ? OR receiver_id = ?", targetUserID, targetUserID)
	tx.Exec("DELETE FROM feedback WHERE user_id = ?", targetUserID)
	tx.Exec("DELETE FROM user WHERE id = ?", targetUserID)

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "注销用户失败，可能存在关联数据"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "用户注销成功"})
}

func AdminDeactivateUser(c *gin.Context) {
	userIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	sessionUserID := c.GetInt64("user_id")
	if targetUserID == sessionUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能禁用自己的账户"})
		return
	}

	var isAdmin bool
	err = database.DB.QueryRow("SELECT is_admin FROM user WHERE id = ?", targetUserID).Scan(&isAdmin)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if isAdmin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能禁用管理员账户"})
		return
	}

	database.DB.Exec("UPDATE user SET is_active = 0 WHERE id = ?", targetUserID)

	c.JSON(http.StatusOK, gin.H{"message": "用户已禁用"})
}

func AdminActivateUser(c *gin.Context) {
	userIDStr := c.Param("user_id")
	targetUserID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	database.DB.Exec("UPDATE user SET is_active = 1 WHERE id = ?", targetUserID)

	c.JSON(http.StatusOK, gin.H{"message": "用户已启用"})
}

func GetUserLastLoginIP(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	var ipAddress string
	var loginTime time.Time
	err = database.DB.QueryRow(
		"SELECT ip_address, login_time FROM user_login_log WHERE user_id = ? ORDER BY login_time DESC LIMIT 1",
		userID,
	).Scan(&ipAddress, &loginTime)

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"user_id":    userID,
			"ip_address": "无登录记录",
			"login_time": nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user_id":    userID,
		"ip_address": ipAddress,
		"login_time": loginTime,
	})
}

type BanUserByIPRequest struct {
	UserID int64 `json:"user_id" binding:"required"`
}

func AdminBanUserByIP(c *gin.Context) {
	var req BanUserByIPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}

	var ipAddress string
	err := database.DB.QueryRow(
		"SELECT ip_address FROM user_login_log WHERE user_id = ? ORDER BY login_time DESC LIMIT 1",
		req.UserID,
	).Scan(&ipAddress)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无法获取用户的IP地址"})
		return
	}

	if ipAddress == "" || ipAddress == "127.0.0.1" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无法封禁此IP地址"})
		return
	}

	sessionUserID := c.GetInt64("user_id")

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "事务启动失败"})
		return
	}

	_, err = tx.Exec("INSERT OR IGNORE INTO banned_ips (ip_address, banned_by) VALUES (?, ?)", ipAddress, sessionUserID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "封禁IP失败"})
		return
	}

	_, err = tx.Exec("UPDATE user SET is_active = 0 WHERE id IN (SELECT DISTINCT user_id FROM user_login_log WHERE ip_address = ?)", ipAddress)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "禁用用户失败"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交事务失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "IP地址已封禁，所有使用该IP登录的用户已被禁用",
		"ip_address": ipAddress,
	})
}

func AdminGetAllUsersWithIP(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT 
			u.id, u.username, u.is_admin, u.is_active, u.created_at,
			COALESCE(l.ip_address, '无登录记录') as last_login_ip,
			COALESCE(l.login_time, '1970-01-01 00:00:00') as last_login_time
		FROM user u
		LEFT JOIN user_login_log l ON u.id = l.user_id
		GROUP BY u.id
		ORDER BY u.id
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败"})
		return
	}
	defer rows.Close()

	type UserWithIP struct {
		ID           int64     `json:"id"`
		Username     string    `json:"username"`
		IsAdmin      bool      `json:"is_admin"`
		IsActive     bool      `json:"is_active"`
		CreatedAt    time.Time `json:"created_at"`
		LastLoginIP  string    `json:"last_login_ip"`
		LastLoginTime string   `json:"last_login_time"`
	}

	users := []UserWithIP{}
	for rows.Next() {
		var user UserWithIP
		var createdAtStr string
		if err := rows.Scan(&user.ID, &user.Username, &user.IsAdmin, &user.IsActive, &createdAtStr, &user.LastLoginIP, &user.LastLoginTime); err != nil {
			continue
		}
		users = append(users, user)
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
	})
}

func DeleteOwnAccount(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var isAdmin bool
	err := database.DB.QueryRow("SELECT is_admin FROM user WHERE id = ?", userID).Scan(&isAdmin)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	if isAdmin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "管理员账户无法注销"})
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "事务启动失败"})
		return
	}

	tx.Exec("DELETE FROM comment WHERE user_id = ? OR message_id IN (SELECT id FROM message WHERE sender_id = ? OR receiver_id = ?)", userID, userID, userID)
	tx.Exec("DELETE FROM like_dislike WHERE user_id = ? OR message_id IN (SELECT id FROM message WHERE sender_id = ? OR receiver_id = ?)", userID, userID, userID)
	tx.Exec("DELETE FROM user_login_log WHERE user_id = ?", userID)
	tx.Exec("DELETE FROM user_announcement_read WHERE user_id = ?", userID)
	tx.Exec("DELETE FROM user_notification WHERE user_id = ?", userID)
	tx.Exec("DELETE FROM message WHERE sender_id = ? OR receiver_id = ?", userID, userID)
	tx.Exec("DELETE FROM feedback WHERE user_id = ?", userID)
	tx.Exec("DELETE FROM user WHERE id = ?", userID)

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "注销账户失败，可能存在关联数据"})
		return
	}

	c.SetCookie("user_id", "", -1, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{"message": "账户注销成功"})
}

type MessageResponse struct {
	ID              int64     `json:"id"`
	SenderID        int64     `json:"sender_id"`
	ReceiverID      *int64    `json:"receiver_id"`
	Content         string    `json:"content"`
	IsPublic        bool      `json:"is_public"`
	SenderUsername  string    `json:"sender_username"`
	ReceiverUsername *string   `json:"receiver_username,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}
