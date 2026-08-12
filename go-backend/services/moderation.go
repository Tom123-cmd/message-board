package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"time"
)

type ModerationRequest struct {
	Model string `json:"model"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
	Temperature float64 `json:"temperature"`
}

type ModerationResponse struct {
	Pass   bool   `json:"pass"`
	Reason string `json:"reason"`
}

var (
	arkClient   *http.Client
	arkAPIKey   string
	arkModel    string
	arkBaseURL  string
)

func InitModerationService(apiKey, model, baseURL string) {
	arkAPIKey = apiKey
	arkModel = model
	arkBaseURL = baseURL
	arkClient = &http.Client{
		Timeout: 30 * time.Second,
	}
}

func ModerateContent(content string) ModerationResponse {
	systemPrompt := `你是一个反馈内容审核机器人。你的任务是审核用户提交的反馈内容是否符合要求。

审核规则：
1. 可以通过的内容（只要满足以下任一条件即可）：
   - 提供了具体问题描述
   - 有明确的改进建议
   - 有建设性的意见
   - 详细描述了使用体验
   - 对某个功能或设计提出了具体的修改建议，哪怕只有一句话
   - 只要不是单纯的负面评价或脏话，都应该通过

2. 不能通过的内容：
   - 只说"垃圾"、"太垃圾了"、"像屎一样"、"辣鸡"等脏话或单纯的负面评价，没有给出具体问题或建议
   - 只有情绪化的抱怨，没有具体内容
   - 内容为空或只有几个字没有实际意义且没有具体信息
   - 人身攻击或辱骂性语言

注意：如果用户提出了具体的修改建议（比如"把颜色改浅一点"、"增加一个功能"等），即使内容较短，也应该通过审核。

返回格式要求（严格按照JSON格式返回，不要添加其他文字）：
{
  "pass": true/false,
  "reason": "说明为什么通过或不通过的具体原因"
}`

	if arkClient == nil || arkAPIKey == "" {
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核服务不可用，已自动通过审核",
		}
	}

	messages := []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: content},
	}

	reqBody := ModerationRequest{
		Model:      arkModel,
		Messages:   messages,
		Temperature: 0.7,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf("JSON序列化失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: fmt.Sprintf("AI审核异常: %v，已自动通过审核", err),
		}
	}

	req, err := http.NewRequest("POST", arkBaseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Printf("创建请求失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: fmt.Sprintf("AI审核异常: %v，已自动通过审核", err),
		}
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+arkAPIKey)

	resp, err := arkClient.Do(req)
	if err != nil {
		log.Printf("AI审核请求失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: fmt.Sprintf("AI审核异常: %v，已自动通过审核", err),
		}
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Printf("读取响应失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: fmt.Sprintf("AI审核异常: %v，已自动通过审核", err),
		}
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("解析响应失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: fmt.Sprintf("AI审核异常: %v，已自动通过审核", err),
		}
	}

	choices, ok := result["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		log.Printf("响应格式错误: %v", result)
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核响应格式错误，已自动通过审核",
		}
	}

	choice0, ok := choices[0].(map[string]interface{})
	if !ok {
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核响应格式错误，已自动通过审核",
		}
	}

	message, ok := choice0["message"].(map[string]interface{})
	if !ok {
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核响应格式错误，已自动通过审核",
		}
	}

	content, ok = message["content"].(string)
	if !ok {
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核响应格式错误，已自动通过审核",
		}
	}

	var moderationResult ModerationResponse
	if err := json.Unmarshal([]byte(content), &moderationResult); err != nil {
		log.Printf("解析审核结果失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核结果解析失败，已自动通过审核",
		}
	}

	return moderationResult
}

func ModerateMessageContent(content string) ModerationResponse {
	systemPrompt := `你是一个留言内容审核机器人。你的任务是审核用户提交的留言内容是否包含侮辱性、攻击性或不当语言。

审核规则：
1. 可以通过的内容：正常友好的交流内容、合理的意见表达

2. 不能通过的内容（检测到以下情况必须拦截）：
   - 任何形式的侮辱性语言，如脏话、骂人话语
   - 人身攻击、嘲讽、贬低他人
   - 威胁、恐吓性语言
   - 种族歧视、性别歧视等歧视性语言
   - 色情低俗内容
   - 利用谐音、变形、拼音首字母等方式辱骂他人的内容（如"谁是鼠标"等影射性侮辱）
   - 其他明显不当的语言表达

返回格式要求（严格按照JSON格式返回，不要添加其他文字）：
{
  "pass": true/false,
  "reason": "说明为什么通过或不通过的具体原因"
}`

	if arkClient == nil || arkAPIKey == "" {
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核服务不可用，已自动通过审核",
		}
	}

	messages := []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: content},
	}

	reqBody := ModerationRequest{
		Model:      arkModel,
		Messages:   messages,
		Temperature: 0.7,
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf("JSON序列化失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: fmt.Sprintf("AI审核异常: %v，已自动通过审核", err),
		}
	}

	req, err := http.NewRequest("POST", arkBaseURL+"/chat/completions", bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Printf("创建请求失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: fmt.Sprintf("AI审核异常: %v，已自动通过审核", err),
		}
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+arkAPIKey)

	resp, err := arkClient.Do(req)
	if err != nil {
		log.Printf("AI审核请求失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: fmt.Sprintf("AI审核异常: %v，已自动通过审核", err),
		}
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Printf("读取响应失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: fmt.Sprintf("AI审核异常: %v，已自动通过审核", err),
		}
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		log.Printf("解析响应失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: fmt.Sprintf("AI审核异常: %v，已自动通过审核", err),
		}
	}

	choices, ok := result["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		log.Printf("响应格式错误: %v", result)
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核响应格式错误，已自动通过审核",
		}
	}

	choice0, ok := choices[0].(map[string]interface{})
	if !ok {
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核响应格式错误，已自动通过审核",
		}
	}

	message, ok := choice0["message"].(map[string]interface{})
	if !ok {
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核响应格式错误，已自动通过审核",
		}
	}

	content, ok = message["content"].(string)
	if !ok {
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核响应格式错误，已自动通过审核",
		}
	}

	var moderationResult ModerationResponse
	if err := json.Unmarshal([]byte(content), &moderationResult); err != nil {
		log.Printf("解析审核结果失败: %v", err)
		return ModerationResponse{
			Pass:   true,
			Reason: "AI审核结果解析失败，已自动通过审核",
		}
	}

	return moderationResult
}
