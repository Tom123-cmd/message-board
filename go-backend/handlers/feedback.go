package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"message-board/database"
	"message-board/services"

	"github.com/gin-gonic/gin"
)

type SubmitFeedbackRequest struct {
	Content string `json:"content" binding:"required"`
}

type FeedbackResponse struct {
	ID               int64  `json:"id"`
	UserID           int64  `json:"user_id"`
	Username         string `json:"username,omitempty"`
	Content          string `json:"content"`
	Status           string `json:"status"`
	ModerationStatus string `json:"moderation_status"`
	ModerationReason string `json:"moderation_reason,omitempty"`
	CreatedAt        string `json:"created_at"`
}

func SubmitFeedback(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req SubmitFeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "反馈内容不能为空"})
		return
	}

	content := req.Content
	if len(content) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "反馈内容不能为空"})
		return
	}

	moderationResult := services.ModerateContent(content)
	passed := moderationResult.Pass
	reason := moderationResult.Reason

	status := "pending"
	moderationStatus := "passed"
	if !passed {
		status = "moderation_rejected"
		moderationStatus = "rejected"
	}

	now := time.Now()
	result, err := database.DB.Exec(
		"INSERT INTO feedback (user_id, content, status, moderation_status, moderation_reason, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		userID, content, status, moderationStatus, reason, now,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交反馈失败"})
		return
	}

	feedbackID, _ := result.LastInsertId()

	if !passed {
		var username string
		database.DB.QueryRow("SELECT username FROM user WHERE id = ?", userID).Scan(&username)
		sendRejectionEmail(username, content, reason)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "反馈已提交",
		"feedback": FeedbackResponse{
			ID:               feedbackID,
			UserID:           userID,
			Content:          content,
			Status:           status,
			ModerationStatus: moderationStatus,
			ModerationReason: reason,
			CreatedAt:        time.Now().Format(time.RFC3339),
		},
	})
}

func sendRejectionEmail(username, content, reason string) {
}

func GetMyFeedback(c *gin.Context) {
	userID := c.GetInt64("user_id")

	rows, err := database.DB.Query(`
		SELECT id, user_id, content, status, moderation_status, moderation_reason, created_at
		FROM feedback
		WHERE user_id = ?
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取反馈失败"})
		return
	}
	defer rows.Close()

	feedbacks := []FeedbackResponse{}
	for rows.Next() {
		var f FeedbackResponse
		var moderationReason sql.NullString
		var createdAt sql.NullString

		if err := rows.Scan(&f.ID, &f.UserID, &f.Content, &f.Status, &f.ModerationStatus, &moderationReason, &createdAt); err != nil {
			continue
		}
		if moderationReason.Valid {
			f.ModerationReason = moderationReason.String
		}
		if createdAt.Valid {
			f.CreatedAt = createdAt.String
		}
		feedbacks = append(feedbacks, f)
	}

	c.JSON(http.StatusOK, gin.H{
		"feedbacks": feedbacks,
	})
}

func GetAllFeedbacks(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT f.id, f.user_id, f.content, f.status, f.moderation_status, f.moderation_reason, f.created_at,
		       u.username
		FROM feedback f
		JOIN user u ON f.user_id = u.id
		WHERE f.moderation_status != 'rejected'
		ORDER BY f.created_at DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取反馈失败"})
		return
	}
	defer rows.Close()

	feedbacks := []FeedbackResponse{}
	for rows.Next() {
		var f FeedbackResponse
		var moderationReason sql.NullString
		var createdAt sql.NullString

		if err := rows.Scan(&f.ID, &f.UserID, &f.Content, &f.Status, &f.ModerationStatus, &moderationReason, &createdAt, &f.Username); err != nil {
			continue
		}
		if moderationReason.Valid {
			f.ModerationReason = moderationReason.String
		}
		if createdAt.Valid {
			f.CreatedAt = createdAt.String
		}
		feedbacks = append(feedbacks, f)
	}

	c.JSON(http.StatusOK, gin.H{
		"feedbacks": feedbacks,
	})
}

func GetPendingFeedbacks(c *gin.Context) {
	GetAllFeedbacks(c)
}

func AcceptFeedback(c *gin.Context) {
	feedbackIDStr := c.Param("feedback_id")
	feedbackID, err := strconv.ParseInt(feedbackIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的反馈ID"})
		return
	}

	database.DB.Exec("UPDATE feedback SET status = 'accepted', notified = 0 WHERE id = ?", feedbackID)

	c.JSON(http.StatusOK, gin.H{"message": "反馈已接收"})
}

func RejectFeedback(c *gin.Context) {
	feedbackIDStr := c.Param("feedback_id")
	feedbackID, err := strconv.ParseInt(feedbackIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的反馈ID"})
		return
	}

	database.DB.Exec("UPDATE feedback SET status = 'rejected', notified = 0 WHERE id = ?", feedbackID)

	c.JSON(http.StatusOK, gin.H{"message": "反馈已屏蔽"})
}

type CheckFeedbackResponse struct {
	ID        int64  `json:"id"`
	Content   string `json:"content"`
	Status    string `json:"status"`
	StatusText string `json:"status_text"`
	CreatedAt string `json:"created_at"`
}

func CheckFeedbackStatus(c *gin.Context) {
	userID := c.GetInt64("user_id")

	rows, err := database.DB.Query(`
		SELECT id, content, status, created_at
		FROM feedback
		WHERE user_id = ? AND notified = 0 AND status IN ('accepted', 'rejected')
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取反馈状态失败"})
		return
	}
	defer rows.Close()

	results := []CheckFeedbackResponse{}
	for rows.Next() {
		var f CheckFeedbackResponse
		if err := rows.Scan(&f.ID, &f.Content, &f.Status, &f.CreatedAt); err != nil {
			continue
		}

		if f.Status == "accepted" {
			f.StatusText = "已接收"
		} else if f.Status == "rejected" {
			f.StatusText = "已屏蔽"
		}

		results = append(results, f)
	}

	if len(results) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"hasMessage": false,
		})
		return
	}

	database.DB.Exec("UPDATE feedback SET notified = 1 WHERE user_id = ? AND notified = 0 AND status IN ('accepted', 'rejected')", userID)

	c.JSON(http.StatusOK, gin.H{
		"hasMessage": true,
		"count":     len(results),
		"results":   results,
	})
}
