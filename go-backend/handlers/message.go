package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"message-board/database"
	"message-board/services"

	"github.com/gin-gonic/gin"
)

type SendMessageRequest struct {
	Content     string  `json:"content" binding:"required"`
	IsPublic    bool    `json:"isPublic"`
	ReceiverID  *int64  `json:"receiverId"`
	ReceiverIDs []int64 `json:"receiverIds"`
}

func SendMessage(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "内容不能为空"})
		return
	}

	content := req.Content
	if len(content) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "留言内容不能为空"})
		return
	}

	moderationResult := services.ModerateMessageContent(content)
	if !moderationResult.Pass {
		c.JSON(http.StatusForbidden, gin.H{"error": "留言内容包含不当语言，请修改后再试"})
		return
	}

	var messageIDs []int64

	if req.IsPublic {
		result, err := database.DB.Exec(
			"INSERT INTO message (sender_id, receiver_id, content, is_public) VALUES (?, NULL, ?, 1)",
			userID, content,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "发送消息失败"})
			return
		}
		id, _ := result.LastInsertId()
		messageIDs = append(messageIDs, id)
	} else if len(req.ReceiverIDs) > 0 {
		for _, receiverID := range req.ReceiverIDs {
			var isActive bool
			err := database.DB.QueryRow("SELECT is_active FROM user WHERE id = ?", receiverID).Scan(&isActive)
			if err != nil || !isActive {
				continue
			}
			result, err := database.DB.Exec(
				"INSERT INTO message (sender_id, receiver_id, content, is_public) VALUES (?, ?, ?, 0)",
				userID, receiverID, content,
			)
			if err != nil {
				continue
			}
			id, _ := result.LastInsertId()
			messageIDs = append(messageIDs, id)
		}
	} else if req.ReceiverID != nil {
		var isActive bool
		err := database.DB.QueryRow("SELECT is_active FROM user WHERE id = ?", *req.ReceiverID).Scan(&isActive)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "收件人不存在"})
			return
		}
		if !isActive {
			c.JSON(http.StatusForbidden, gin.H{"error": "收件人账户已被禁用"})
			return
		}
		result, err := database.DB.Exec(
			"INSERT INTO message (sender_id, receiver_id, content, is_public) VALUES (?, ?, ?, 0)",
			userID, *req.ReceiverID, content,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "发送消息失败"})
			return
		}
		id, _ := result.LastInsertId()
		messageIDs = append(messageIDs, id)
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "收件人不能为空"})
		return
	}

	messages := getMessagesByIDs(messageIDs)

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
	})
}

func getMessagesByIDs(ids []int64) []MessageResponse {
	messages := []MessageResponse{}
	for _, id := range ids {
		var msg MessageResponse
		var senderUsername string
		var receiverUsername sql.NullString

		err := database.DB.QueryRow(`
			SELECT m.id, m.sender_id, m.receiver_id, m.content, m.is_public, m.created_at,
			       u.username
			FROM message m
			JOIN user u ON m.sender_id = u.id
			WHERE m.id = ?
		`, id).Scan(&msg.ID, &msg.SenderID, &msg.ReceiverID, &msg.Content, &msg.IsPublic, &msg.CreatedAt, &senderUsername)

		if err != nil {
			continue
		}

		msg.SenderUsername = senderUsername

		if msg.ReceiverID != nil {
			database.DB.QueryRow("SELECT username FROM user WHERE id = ?", *msg.ReceiverID).Scan(&receiverUsername)
			if receiverUsername.Valid {
				msg.ReceiverUsername = &receiverUsername.String
			}
		}

		messages = append(messages, msg)
	}
	return messages
}

func GetAllMessages(c *gin.Context) {
	userID := c.GetInt64("user_id")

	senderID := c.Query("sender_id")
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")
	sortBy := c.DefaultQuery("sort_by", "created_at")
	sortOrder := c.DefaultQuery("sort_order", "desc")
	groupBy := c.Query("group_by")

	query := `
		SELECT m.id, m.sender_id, m.receiver_id, m.content, m.is_public, m.created_at,
		       u.username
		FROM message m
		JOIN user u ON m.sender_id = u.id
		WHERE (m.receiver_id = ? OR m.sender_id = ? OR m.is_public = 1)
	`
	args := []interface{}{userID, userID}

	if senderID != "" {
		query += " AND m.sender_id = ?"
		args = append(args, senderID)
	}
	if startTime != "" {
		query += " AND m.created_at >= ?"
		args = append(args, startTime)
	}
	if endTime != "" {
		query += " AND m.created_at <= ?"
		args = append(args, endTime)
	}

	if sortBy == "created_at" {
		if sortOrder == "asc" {
			query += " ORDER BY m.created_at ASC"
		} else {
			query += " ORDER BY m.created_at DESC"
		}
	}

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取消息失败"})
		return
	}
	defer rows.Close()

	messages := []MessageResponse{}
	groupedMessages := make(map[string][]MessageResponse)

	for rows.Next() {
		var msg MessageResponse
		var receiverUsername sql.NullString

		if err := rows.Scan(&msg.ID, &msg.SenderID, &msg.ReceiverID, &msg.Content, &msg.IsPublic, &msg.CreatedAt, &msg.SenderUsername); err != nil {
			continue
		}

		if msg.ReceiverID != nil {
			database.DB.QueryRow("SELECT username FROM user WHERE id = ?", *msg.ReceiverID).Scan(&receiverUsername)
			if receiverUsername.Valid {
				msg.ReceiverUsername = &receiverUsername.String
			}
		}

		if groupBy == "sender" {
			key := msg.SenderUsername
			groupedMessages[key] = append(groupedMessages[key], msg)
		} else if groupBy == "date" {
			key := msg.CreatedAt.Format("2006-01-02")
			groupedMessages[key] = append(groupedMessages[key], msg)
		} else {
			messages = append(messages, msg)
		}
	}

	if groupBy != "" {
		groups := []string{}
		for k := range groupedMessages {
			groups = append(groups, k)
		}
		c.JSON(http.StatusOK, gin.H{
			"grouped_messages": groupedMessages,
			"groups":           groups,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
	})
}

func GetPublicMessages(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT m.id, m.sender_id, m.receiver_id, m.content, m.is_public, m.created_at,
		       u.username
		FROM message m
		JOIN user u ON m.sender_id = u.id
		WHERE m.is_public = 1
		ORDER BY m.created_at DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取消息失败"})
		return
	}
	defer rows.Close()

	messages := []MessageResponse{}
	for rows.Next() {
		var msg MessageResponse
		if err := rows.Scan(&msg.ID, &msg.SenderID, &msg.ReceiverID, &msg.Content, &msg.IsPublic, &msg.CreatedAt, &msg.SenderUsername); err != nil {
			continue
		}
		messages = append(messages, msg)
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
	})
}

func GetReceivedMessages(c *gin.Context) {
	userID := c.GetInt64("user_id")

	rows, err := database.DB.Query(`
		SELECT m.id, m.sender_id, m.receiver_id, m.content, m.is_public, m.created_at,
		       u.username
		FROM message m
		JOIN user u ON m.sender_id = u.id
		WHERE m.receiver_id = ? OR m.is_public = 1
		ORDER BY m.created_at DESC
	`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取消息失败"})
		return
	}
	defer rows.Close()

	messages := []MessageResponse{}
	for rows.Next() {
		var msg MessageResponse
		var receiverUsername sql.NullString

		if err := rows.Scan(&msg.ID, &msg.SenderID, &msg.ReceiverID, &msg.Content, &msg.IsPublic, &msg.CreatedAt, &msg.SenderUsername); err != nil {
			continue
		}

		if msg.ReceiverID != nil {
			database.DB.QueryRow("SELECT username FROM user WHERE id = ?", *msg.ReceiverID).Scan(&receiverUsername)
			if receiverUsername.Valid {
				msg.ReceiverUsername = &receiverUsername.String
			}
		}

		messages = append(messages, msg)
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
	})
}

func GetSentMessages(c *gin.Context) {
	userID := c.GetInt64("user_id")

	senderID := c.Query("sender_id")
	startTime := c.Query("start_time")
	endTime := c.Query("end_time")
	sortBy := c.DefaultQuery("sort_by", "created_at")
	sortOrder := c.DefaultQuery("sort_order", "desc")
	groupBy := c.Query("group_by")

	query := `
		SELECT m.id, m.sender_id, m.receiver_id, m.content, m.is_public, m.created_at,
		       u.username
		FROM message m
		JOIN user u ON m.sender_id = u.id
		WHERE m.sender_id = ?
	`
	args := []interface{}{userID}

	if senderID != "" {
		query += " AND m.sender_id = ?"
		args = append(args, senderID)
	}
	if startTime != "" {
		query += " AND m.created_at >= ?"
		args = append(args, startTime)
	}
	if endTime != "" {
		query += " AND m.created_at <= ?"
		args = append(args, endTime)
	}

	if sortBy == "created_at" {
		if sortOrder == "asc" {
			query += " ORDER BY m.created_at ASC"
		} else {
			query += " ORDER BY m.created_at DESC"
		}
	}

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取消息失败"})
		return
	}
	defer rows.Close()

	messages := []MessageResponse{}
	groupedMessages := make(map[string][]MessageResponse)

	for rows.Next() {
		var msg MessageResponse
		var receiverUsername sql.NullString

		if err := rows.Scan(&msg.ID, &msg.SenderID, &msg.ReceiverID, &msg.Content, &msg.IsPublic, &msg.CreatedAt, &msg.SenderUsername); err != nil {
			continue
		}

		if msg.ReceiverID != nil {
			database.DB.QueryRow("SELECT username FROM user WHERE id = ?", *msg.ReceiverID).Scan(&receiverUsername)
			if receiverUsername.Valid {
				msg.ReceiverUsername = &receiverUsername.String
			}
		}

		if groupBy == "sender" {
			key := msg.SenderUsername
			groupedMessages[key] = append(groupedMessages[key], msg)
		} else if groupBy == "date" {
			key := msg.CreatedAt.Format("2006-01-02")
			groupedMessages[key] = append(groupedMessages[key], msg)
		} else {
			messages = append(messages, msg)
		}
	}

	if groupBy != "" {
		groups := []string{}
		for k := range groupedMessages {
			groups = append(groups, k)
		}
		c.JSON(http.StatusOK, gin.H{
			"grouped_messages": groupedMessages,
			"groups":           groups,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
	})
}

func AdminGetAllMessages(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT m.id, m.sender_id, m.receiver_id, m.content, m.is_public, m.created_at,
		       u.username
		FROM message m
		JOIN user u ON m.sender_id = u.id
		ORDER BY m.created_at DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取消息失败"})
		return
	}
	defer rows.Close()

	messages := []MessageResponse{}
	for rows.Next() {
		var msg MessageResponse
		var receiverUsername sql.NullString

		if err := rows.Scan(&msg.ID, &msg.SenderID, &msg.ReceiverID, &msg.Content, &msg.IsPublic, &msg.CreatedAt, &msg.SenderUsername); err != nil {
			continue
		}

		if msg.ReceiverID != nil {
			database.DB.QueryRow("SELECT username FROM user WHERE id = ?", *msg.ReceiverID).Scan(&receiverUsername)
			if receiverUsername.Valid {
				msg.ReceiverUsername = &receiverUsername.String
			}
		}

		messages = append(messages, msg)
	}

	c.JSON(http.StatusOK, gin.H{
		"messages": messages,
	})
}

func DeleteMessage(c *gin.Context) {
	userID := c.GetInt64("user_id")
	isAdmin, _ := c.Get("is_admin")

	messageIDStr := c.Param("message_id")
	messageID, err := strconv.ParseInt(messageIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的消息ID"})
		return
	}

	var senderID int64
	err = database.DB.QueryRow("SELECT sender_id FROM message WHERE id = ?", messageID).Scan(&senderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "留言不存在"})
		return
	}

	if !isAdmin.(bool) && senderID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "只能删除自己的留言"})
		return
	}

	// Delete related records first so the foreign key constraints on
	// comment/like_dislike don't block removal of the message itself.
	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败，请稍后重试"})
		return
	}

	for _, stmt := range []string{
		"DELETE FROM comment WHERE message_id = ?",
		"DELETE FROM like_dislike WHERE message_id = ?",
		"DELETE FROM message WHERE id = ?",
	} {
		if _, err := tx.Exec(stmt, messageID); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败，请稍后重试"})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败，请稍后重试"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
