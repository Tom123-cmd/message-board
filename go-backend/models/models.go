package models

import (
	"time"
)

type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	DeviceID  string    `json:"device_id,omitempty"`
	IsAdmin   bool      `json:"is_admin"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

type Message struct {
	ID         int64     `json:"id"`
	SenderID   int64     `json:"sender_id"`
	ReceiverID *int64    `json:"receiver_id"`
	Content    string    `json:"content"`
	IsPublic   bool      `json:"is_public"`
	CreatedAt  time.Time `json:"created_at"`
	Sender     *User     `json:"sender,omitempty"`
	Receiver   *User     `json:"receiver,omitempty"`
}

type Feedback struct {
	ID                int64     `json:"id"`
	UserID            int64     `json:"user_id"`
	Content           string    `json:"content"`
	Status            string    `json:"status"`
	ModerationStatus  string    `json:"moderation_status"`
	ModerationResult  string    `json:"moderation_result,omitempty"`
	ModerationReason  string    `json:"moderation_reason,omitempty"`
	Notified          bool      `json:"notified"`
	CreatedAt         time.Time `json:"created_at"`
	User              *User     `json:"user,omitempty"`
}

type UserLoginLog struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	IPAddress string    `json:"ip_address"`
	LoginTime time.Time `json:"login_time"`
}

type BannedIP struct {
	ID        int64     `json:"id"`
	IPAddress string    `json:"ip_address"`
	BannedAt  time.Time `json:"banned_at"`
	BannedBy  int64     `json:"banned_by"`
}

type Announcement struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedBy int64     `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type Notification struct {
	ID                 int64     `json:"id"`
	Title              string    `json:"title"`
	Content            string    `json:"content"`
	CreatedBy          int64     `json:"created_by"`
	IsGlobal           bool      `json:"is_global"`
	RequiredViewSecs   int       `json:"required_view_secs"`
	CreatedAt          time.Time `json:"created_at"`
}

type UserNotification struct {
	ID             int64      `json:"id"`
	UserID         int64      `json:"user_id"`
	NotificationID int64      `json:"notification_id"`
	WatchedAt      *time.Time `json:"watched_at,omitempty"`
	Notification   *Notification `json:"notification,omitempty"`
}

type UserAnnouncementRead struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"user_id"`
	AnnouncementID int64     `json:"announcement_id"`
	ReadAt         time.Time `json:"read_at"`
}
