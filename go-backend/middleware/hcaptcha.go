package middleware

import (
	"bytes"
	"encoding/json"
	"io/ioutil"
	"net/http"
	"strings"

	"message-board/config"
	"message-board/handlers"

	"github.com/gin-gonic/gin"
)

func HcaptchaRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg := config.LoadConfig()
		if !cfg.TianaiCaptchaEnabled {
			c.Next()
			return
		}

		var token string

		contentType := c.GetHeader("Content-Type")
		if strings.Contains(contentType, "application/json") {
			rawData, err := c.GetRawData()
			if err == nil {
				var body map[string]interface{}
				if json.Unmarshal(rawData, &body) == nil {
					if t, ok := body["hcaptcha_token"].(string); ok {
						token = t
					}
				}
				c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(rawData))
			}
		} else {
			token = c.PostForm("hcaptcha_token")
		}

		if !handlers.VerifyCaptchaToken(token) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "请完成人机验证"})
			c.Abort()
			return
		}

		c.Next()
	}
}
