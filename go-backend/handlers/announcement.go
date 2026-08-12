package handlers

import (
	"net/http"
	"strconv"
	"time"

	"message-board/database"
	"message-board/models"

	"github.com/gin-gonic/gin"
)

type CreateAnnouncementRequest struct {
	Title   string `json:"title" binding:"required"`
	Content string `json:"content" binding:"required"`
}

func CreateAnnouncement(c *gin.Context) {
	userID := c.GetInt64("user_id")

	var req CreateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "标题和内容不能为空"})
		return
	}

	if len(req.Title) == 0 || len(req.Content) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "标题和内容不能为空"})
		return
	}

	result, err := database.DB.Exec(
		"INSERT INTO announcement (title, content, created_by) VALUES (?, ?, ?)",
		req.Title, req.Content, userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建公告失败"})
		return
	}

	announcementID, _ := result.LastInsertId()

	var announcement models.Announcement
	err = database.DB.QueryRow(
		"SELECT id, title, content, created_by, created_at FROM announcement WHERE id = ?",
		announcementID,
	).Scan(&announcement.ID, &announcement.Title, &announcement.Content, &announcement.CreatedBy, &announcement.CreatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取公告信息失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "公告创建成功",
		"announcement": announcement,
	})
}

func GetUnreadAnnouncements(c *gin.Context) {
	userID := c.GetInt64("user_id")

	rows, err := database.DB.Query(`
		SELECT a.id, a.title, a.content, a.created_by, a.created_at
		FROM announcement a
		WHERE a.id NOT IN (
			SELECT uar.announcement_id 
			FROM user_announcement_read uar 
			WHERE uar.user_id = ?
		)
		ORDER BY a.created_at DESC
	`, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取公告失败"})
		return
	}
	defer rows.Close()

	announcements := []models.Announcement{}
	for rows.Next() {
		var ann models.Announcement
		if err := rows.Scan(&ann.ID, &ann.Title, &ann.Content, &ann.CreatedBy, &ann.CreatedAt); err != nil {
			continue
		}
		announcements = append(announcements, ann)
	}

	c.JSON(http.StatusOK, gin.H{
		"announcements": announcements,
	})
}

func MarkAnnouncementAsRead(c *gin.Context) {
	userID := c.GetInt64("user_id")
	announcementIDStr := c.Param("announcement_id")
	announcementID, err := strconv.ParseInt(announcementIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的公告ID"})
		return
	}

	_, err = database.DB.Exec(
		"INSERT OR IGNORE INTO user_announcement_read (user_id, announcement_id) VALUES (?, ?)",
		userID, announcementID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "标记失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已标记为已读"})
}

func GetAllAnnouncements(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT a.id, a.title, a.content, a.created_by, a.created_at, u.username
		FROM announcement a
		LEFT JOIN user u ON a.created_by = u.id
		ORDER BY a.created_at DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取公告列表失败"})
		return
	}
	defer rows.Close()

	type AnnouncementWithCreator struct {
		models.Announcement
		CreatorUsername string `json:"creator_username"`
	}

	announcements := []AnnouncementWithCreator{}
	for rows.Next() {
		var ann AnnouncementWithCreator
		var createdAtStr string
		if err := rows.Scan(&ann.ID, &ann.Title, &ann.Content, &ann.CreatedBy, &createdAtStr, &ann.CreatorUsername); err != nil {
			continue
		}
		ann.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		announcements = append(announcements, ann)
	}

	c.JSON(http.StatusOK, gin.H{
		"announcements": announcements,
	})
}

func DeleteAnnouncement(c *gin.Context) {
	announcementIDStr := c.Param("announcement_id")
	announcementID, err := strconv.ParseInt(announcementIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的公告ID"})
		return
	}

	var exists int
	err = database.DB.QueryRow("SELECT COUNT(*) FROM announcement WHERE id = ?", announcementID).Scan(&exists)
	if err != nil || exists == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "公告不存在"})
		return
	}

	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "事务启动失败"})
		return
	}

	_, err = tx.Exec("DELETE FROM user_announcement_read WHERE announcement_id = ?", announcementID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除公告阅读记录失败"})
		return
	}

	_, err = tx.Exec("DELETE FROM announcement WHERE id = ?", announcementID)
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除公告失败"})
		return
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交事务失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "公告删除成功"})
}
