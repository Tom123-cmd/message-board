package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	SecretKey            string
	DatabasePath         string
	ARK_API_KEY          string
	ARK_Model            string
	ARK_Base_URL         string
	NotificationEmail    string
	TianaiCaptchaEnabled bool
}

// LoadConfig reads configuration from environment variables.
// ARK_API_KEY is required for the AI moderation feature; all other
// settings have development-friendly defaults.
func LoadConfig() *Config {
	secretKey := os.Getenv("MESSAGE_BOARD_SECRET")
	if secretKey == "" {
		secretKey = "dev-secret-change-me"
	}

	dbPath := os.Getenv("MESSAGE_BOARD_DB")
	if dbPath == "" {
		dbPath = filepath.Join("instance", "message-board.db")
	}

	arkModel := os.Getenv("ARK_MODEL")
	if arkModel == "" {
		arkModel = "doubao-seedream-4-0"
	}

	return &Config{
		SecretKey:            secretKey,
		DatabasePath:         dbPath,
		ARK_API_KEY:          os.Getenv("ARK_API_KEY"),
		ARK_Model:            arkModel,
		ARK_Base_URL:         "https://ark.cn-beijing.volces.com/api/v3",
		NotificationEmail:    os.Getenv("NOTIFICATION_EMAIL"),
		TianaiCaptchaEnabled: os.Getenv("TIANAI_CAPTCHA_ENABLED") != "false",
	}
}
