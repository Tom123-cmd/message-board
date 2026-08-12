package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"message-board/database"
	"message-board/services"

	"github.com/gin-gonic/gin"
)

type SubmitCommentRequest struct {
	MessageID int64  `json:"message_id" binding:"required"`
	Content   string `json:"content" binding:"required"`
}

type CommentResponse struct {
	ID                int64  `json:"id"`
	MessageID         int64  `json:"message_id"`
	UserID            int64  `json:"user_id"`
	Username          string `json:"username"`
	Content           string `json:"content"`
	ModerationStatus  string `json:"moderation_status"`
	ModerationReason  string `json:"moderation_reason,omitempty"`
	CreatedAt         string `json:"created_at"`
}

func SubmitComment(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req SubmitCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	content := req.Content
	if len(content) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "评论内容不能为空"})
		return
	}

	moderationResult := services.ModerateMessageContent(content)
	passed := moderationResult.Pass
	reason := moderationResult.Reason

	moderationStatus := "passed"
	if !passed {
		moderationStatus = "rejected"
	}

	result, err := database.DB.Exec(
		"INSERT INTO comment (message_id, user_id, content, moderation_status, moderation_reason) VALUES (?, ?, ?, ?, ?)",
		req.MessageID, userID, content, moderationStatus, reason,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交评论失败"})
		return
	}

	commentID, _ := result.LastInsertId()

	var username string
	database.DB.QueryRow("SELECT username FROM user WHERE id = ?", userID).Scan(&username)

	if !passed {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "评论内容包含不当语言，请修改后再试",
			"comment": CommentResponse{
				ID:               commentID,
				MessageID:        req.MessageID,
				UserID:           userID,
				Username:         username,
				Content:          content,
				ModerationStatus: moderationStatus,
				ModerationReason: reason,
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "评论已提交",
		"comment": CommentResponse{
			ID:               commentID,
			MessageID:        req.MessageID,
			UserID:           userID,
			Username:         username,
			Content:          content,
			ModerationStatus: moderationStatus,
			ModerationReason: reason,
		},
	})
}

func GetCommentsByMessage(c *gin.Context) {
	messageIDStr := c.Param("message_id")
	messageID, err := strconv.ParseInt(messageIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的消息ID"})
		return
	}

	rows, err := database.DB.Query(`
		SELECT c.id, c.message_id, c.user_id, c.content, c.moderation_status, c.moderation_reason, c.created_at,
		       u.username
		FROM comment c
		JOIN user u ON c.user_id = u.id
		WHERE c.message_id = ? AND c.moderation_status = 'passed'
		ORDER BY c.created_at DESC
	`, messageID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取评论失败"})
		return
	}
	defer rows.Close()

	comments := []CommentResponse{}
	for rows.Next() {
		var c CommentResponse
		var moderationReason sql.NullString
		var createdAt sql.NullString

		if err := rows.Scan(&c.ID, &c.MessageID, &c.UserID, &c.Content, &c.ModerationStatus, &moderationReason, &createdAt, &c.Username); err != nil {
			continue
		}
		if moderationReason.Valid {
			c.ModerationReason = moderationReason.String
		}
		if createdAt.Valid {
			c.CreatedAt = createdAt.String
		}
		comments = append(comments, c)
	}

	c.JSON(http.StatusOK, gin.H{
		"comments": comments,
	})
}

type LikeDislikeRequest struct {
	MessageID int64  `json:"message_id" binding:"required"`
	Type      string `json:"type" binding:"required"`
}

func ToggleLikeDislike(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req LikeDislikeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if req.Type != "like" && req.Type != "dislike" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "类型必须是 like 或 dislike"})
		return
	}

	var existingType string
	err := database.DB.QueryRow(`
		SELECT type FROM like_dislike WHERE message_id = ? AND user_id = ?
	`, req.MessageID, userID).Scan(&existingType)

	if err == sql.ErrNoRows {
		_, err := database.DB.Exec(
			"INSERT INTO like_dislike (message_id, user_id, type) VALUES (?, ?, ?)",
			req.MessageID, userID, req.Type,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
			return
		}
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
		return
	} else {
		if existingType == req.Type {
			_, err := database.DB.Exec(
				"DELETE FROM like_dislike WHERE message_id = ? AND user_id = ?",
				req.MessageID, userID,
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
				return
			}
		} else {
			_, err := database.DB.Exec(
				"UPDATE like_dislike SET type = ? WHERE message_id = ? AND user_id = ?",
				req.Type, req.MessageID, userID,
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "操作失败"})
				return
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "操作成功"})
}

func GetLikeDislikeStats(c *gin.Context) {
	messageIDStr := c.Param("message_id")
	messageID, err := strconv.ParseInt(messageIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的消息ID"})
		return
	}

	var likeCount, dislikeCount int64
	err = database.DB.QueryRow(`
		SELECT 
			(SELECT COUNT(*) FROM like_dislike WHERE message_id = ? AND type = 'like') as like_count,
			(SELECT COUNT(*) FROM like_dislike WHERE message_id = ? AND type = 'dislike') as dislike_count
	`, messageID, messageID).Scan(&likeCount, &dislikeCount)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取统计失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"like_count":    likeCount,
		"dislike_count": dislikeCount,
	})
}

func GetUserLikeDislikeStatus(c *gin.Context) {
	userID := c.GetInt64("user_id")
	messageIDStr := c.Param("message_id")
	messageID, err := strconv.ParseInt(messageIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的消息ID"})
		return
	}

	var status string
	err = database.DB.QueryRow(`
		SELECT type FROM like_dislike WHERE message_id = ? AND user_id = ?
	`, messageID, userID).Scan(&status)

	if err == sql.ErrNoRows {
		status = ""
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取状态失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": status,
	})
}