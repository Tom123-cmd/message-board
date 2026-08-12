package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"message-board/config"

	"github.com/gin-gonic/gin"
	"github.com/tianaiyouqing/tianai-captcha-go/application"
	"github.com/tianaiyouqing/tianai-captcha-go/common"
	"github.com/tianaiyouqing/tianai-captcha-go/common/model"
	"github.com/tianaiyouqing/tianai-captcha-go/resource"
)

var CaptchaApp *application.TianAiCaptchaApplication

var (
	captchaTokens     = make(map[string]time.Time)
	captchaTokensLock sync.Mutex
)

func getExecutableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func loadCaptchaResources(store *resource.MemoryImageCaptchaResourceStore) {
	possibleDirs := []string{
		filepath.Join(getExecutableDir(), "captcha-resources"),
		filepath.Join(getExecutableDir(), "go-backend", "captcha-resources"),
		filepath.Join(".", "captcha-resources"),
	}

	for _, resourceDir := range possibleDirs {
		entries, err := os.ReadDir(resourceDir)
		if err != nil {
			continue
		}
		count := 0
		for _, entry := range entries {
			if !entry.IsDir() {
				name := entry.Name()
				if len(name) > 3 && name[:3] == "bg_" {
					filePath := filepath.Join(resourceDir, name)
					if _, err := os.Stat(filePath); err == nil {
						store.AddResource(common.CAPTCHA_NAME_SLIDER, &model.Resource{
							ResourceType: "file",
							Data:         filePath,
						})
						count++
					}
				}
			}
		}
		if count > 0 {
			fmt.Printf("已加载 %d 张自定义背景图\n", count)
			return
		}
	}
	fmt.Println("未找到自定义背景图，使用默认模板")
}

func InitCaptcha() {
	builder := application.NewBuilder()

	store := resource.NewMemoryImageCaptchaResourceStore()

	for _, t := range resource.GetDefaultSliderTemplates() {
		store.AddTemplate(common.CAPTCHA_NAME_SLIDER, t)
	}
	for _, t := range resource.GetDefaultRotateTemplate() {
		store.AddTemplate(common.CAPTCHA_NAME_ROTATE, t)
	}

	loadCaptchaResources(store)

	builder.SetResourceStore(store)

	builder.AddProvider(application.CreateSliderProvider())
	builder.AddProvider(application.CreateRotateProvider())
	builder.AddProvider(application.CreateWordClickProvider(nil))

	CaptchaApp = builder.Build()
}

func generateCaptchaToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func StoreCaptchaToken(token string) {
	captchaTokensLock.Lock()
	defer captchaTokensLock.Unlock()
	captchaTokens[token] = time.Now().Add(5 * time.Minute)
	cleanExpiredTokens()
}

func VerifyCaptchaToken(token string) bool {
	captchaTokensLock.Lock()
	defer captchaTokensLock.Unlock()
	expiry, ok := captchaTokens[token]
	if !ok {
		return false
	}
	if time.Now().After(expiry) {
		delete(captchaTokens, token)
		return false
	}
	delete(captchaTokens, token)
	return true
}

func cleanExpiredTokens() {
	now := time.Now()
	for token, expiry := range captchaTokens {
		if now.After(expiry) {
			delete(captchaTokens, token)
		}
	}
}

func GenCaptcha(c *gin.Context) {
	captcha, err := CaptchaApp.GenerateCaptcha(&model.GenerateParam{
		CaptchaName: "SLIDER",
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"msg":     "success",
		"id":      captcha.Id,
		"captcha": captcha,
	})
}

type ValidParam struct {
	Id   string                  `json:"id" binding:"required"`
	Data model.ImageCaptchaTrack `json:"data" binding:"required"`
}

func CheckCaptcha(c *gin.Context) {
	cfg := config.LoadConfig()
	if !cfg.TianaiCaptchaEnabled {
		token := generateCaptchaToken()
		StoreCaptchaToken(token)
		c.JSON(http.StatusOK, gin.H{
			"code": 200,
			"msg":  "success",
			"data": gin.H{"token": token},
		})
		return
	}

	validParam := new(ValidParam)
	if err := c.ShouldBindJSON(validParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 400,
			"msg":  "参数错误",
		})
		return
	}

	valid, err := CaptchaApp.Valid(validParam.Id, &validParam.Data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 500,
			"msg":  err.Error(),
		})
		return
	}

	if valid.Code != 200 {
		c.JSON(http.StatusOK, valid)
		return
	}

	token := generateCaptchaToken()
	StoreCaptchaToken(token)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "success",
		"data": gin.H{"token": token},
	})
}
