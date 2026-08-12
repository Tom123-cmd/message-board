package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"message-board/database"
	"message-board/models"

	"github.com/gin-gonic/gin"
)

type CreateNotificationRequest struct {
	Title            string  `json:"title" binding:"required"`
	Content          string  `json:"content" binding:"required"`
	UserIDs          []int64 `json:"user_ids"`
	IsGlobal         bool    `json:"is_global"`
	RequiredViewSecs int     `json:"required_view_secs"`
}

func AdminCreateNotification(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req CreateNotificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "标题和内容不能为空"})
		return
	}

	if len(req.Title) == 0 || len(req.Content) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "标题和内容不能为空"})
		return
	}

	if req.RequiredViewSecs <= 0 {
		req.RequiredViewSecs = 5
	}
	if req.RequiredViewSecs > 300 {
		req.RequiredViewSecs = 300
	}

	if !req.IsGlobal && len(req.UserIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择目标用户或选择全局发送"})
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "事务启动失败"})
		return
	}

	result, err := tx.Exec(
		"INSERT INTO notification (title, content, created_by, is_global, required_view_secs) VALUES (?, ?, ?, ?, ?)",
		req.Title, req.Content, userID, req.IsGlobal, req.RequiredViewSecs,
	)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建通知失败"})
		return
	}

	notificationID, _ := result.LastInsertId()

	if req.IsGlobal {
		rows, err := tx.Query("SELECT id FROM user WHERE is_active = 1")
		if err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户列表失败"})
			return
		}
		defer rows.Close()

		var targetIDs []int64
		for rows.Next() {
			var uid int64
			rows.Scan(&uid)
			if uid != userID {
				targetIDs = append(targetIDs, uid)
			}
		}

		for _, uid := range targetIDs {
			tx.Exec(
				"INSERT OR IGNORE INTO user_notification (user_id, notification_id) VALUES (?, ?)",
				uid, notificationID,
			)
		}
	} else {
		for _, targetID := range req.UserIDs {
			if targetID == userID {
				continue
			}
			tx.Exec(
				"INSERT OR IGNORE INTO user_notification (user_id, notification_id) VALUES (?, ?)",
				targetID, notificationID,
			)
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交事务失败"})
		return
	}

	var notification models.Notification
	database.DB.QueryRow(
		"SELECT id, title, content, created_by, is_global, required_view_secs, created_at FROM notification WHERE id = ?",
		notificationID,
	).Scan(&notification.ID, &notification.Title, &notification.Content, &notification.CreatedBy,
		&notification.IsGlobal, &notification.RequiredViewSecs, &notification.CreatedAt)

	c.JSON(http.StatusOK, gin.H{
		"message":      "通知发送成功",
		"notification": notification,
	})
}

func GetPendingNotifications(c *gin.Context) {
	userID := c.GetInt64("user_id")

	rows, err := database.DB.Query(`
		SELECT n.id, n.title, n.content, n.created_by, n.is_global, n.required_view_secs, n.created_at
		FROM notification n
		INNER JOIN user_notification un ON n.id = un.notification_id
		WHERE un.user_id = ? AND un.watched_at IS NULL
		ORDER BY n.created_at ASC
	`, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取通知失败"})
		return
	}
	defer rows.Close()

	notifications := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedBy, &n.IsGlobal, &n.RequiredViewSecs, &n.CreatedAt); err != nil {
			continue
		}
		notifications = append(notifications, n)
	}

	c.JSON(http.StatusOK, gin.H{
		"notifications": notifications,
	})
}

func MarkNotificationWatched(c *gin.Context) {
	userID := c.GetInt64("user_id")
	notifIDStr := c.Param("notification_id")
	notifID, err := strconv.ParseInt(notifIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的通知ID"})
		return
	}

	var watchedAt sql.NullTime
	err = database.DB.QueryRow(
		"SELECT watched_at FROM user_notification WHERE user_id = ? AND notification_id = ?",
		userID, notifID,
	).Scan(&watchedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "通知不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		}
		return
	}

	if watchedAt.Valid {
		c.JSON(http.StatusOK, gin.H{"message": "已标记为已读"})
		return
	}

	_, err = database.DB.Exec(
		"UPDATE user_notification SET watched_at = CURRENT_TIMESTAMP WHERE user_id = ? AND notification_id = ?",
		userID, notifID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "标记失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已标记为已读"})
}

func AdminGetAllNotifications(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT n.id, n.title, n.content, n.created_by, n.is_global, n.required_view_secs, n.created_at, COALESCE(u.username, '')
		FROM notification n
		LEFT JOIN user u ON n.created_by = u.id
		ORDER BY n.created_at DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取通知列表失败"})
		return
	}
	defer rows.Close()

	type NotificationWithCreator struct {
		models.Notification
		CreatorUsername string `json:"creator_username"`
	}

	notifications := []NotificationWithCreator{}
	for rows.Next() {
		var n NotificationWithCreator
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedBy, &n.IsGlobal, &n.RequiredViewSecs, &n.CreatedAt, &n.CreatorUsername); err != nil {
			continue
		}
		notifications = append(notifications, n)
	}

	c.JSON(http.StatusOK, gin.H{
		"notifications": notifications,
	})
}

func AdminDeleteNotification(c *gin.Context) {
	notifIDStr := c.Param("notification_id")
	notifID, err := strconv.ParseInt(notifIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的通知ID"})
		return
	}

	var exists int
	err = database.DB.QueryRow("SELECT COUNT(*) FROM notification WHERE id = ?", notifID).Scan(&exists)
	if err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "通知不存在"})
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "事务启动失败"})
		return
	}

	tx.Exec("DELETE FROM user_notification WHERE notification_id = ?", notifID)
	tx.Exec("DELETE FROM notification WHERE id = ?", notifID)

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "通知删除成功"})
}

func GetUsersByIDs(c *gin.Context) {
	idsStr := c.Query("ids")
	if idsStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请提供用户ID"})
		return
	}

	idStrs := strings.Split(idsStr, ",")
	ids := make([]int64, 0, len(idStrs))
	placeholders := make([]string, 0, len(idStrs))
	args := make([]interface{}, 0, len(idStrs))

	for _, idStr := range idStrs {
		id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
		if err == nil {
			ids = append(ids, id)
			placeholders = append(placeholders, "?")
			args = append(args, id)
		}
	}

	if len(ids) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户ID"})
		return
	}

	query := "SELECT id, username FROM user WHERE id IN (" + strings.Join(placeholders, ",") + ")"
	rows, err := database.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询用户失败"})
		return
	}
	defer rows.Close()

	users := []struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	}{}
	for rows.Next() {
		var u struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
		}
		rows.Scan(&u.ID, &u.Username)
		users = append(users, u)
	}

	c.JSON(http.StatusOK, gin.H{"users": users})
}
