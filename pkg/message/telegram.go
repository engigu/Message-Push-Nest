package message

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"time"
)

type telegramResponse struct {
	Ok          bool   `json:"ok"`
	Description string `json:"description"`
}

type Telegram struct {
	BotToken string
	ChatID   string
	ApiHost  string // 可选的自定义API地址（优先级最高）
	ProxyURL string // 可选的代理地址，支持 http://、https://、socks5:// 格式
}

func (t *Telegram) Request(params map[string]interface{}) ([]byte, error) {
	apiURL := t.getAPIURL()

	// 构建请求体
	data := url.Values{}
	for key, value := range params {
		data.Set(key, fmt.Sprintf("%v", value))
	}

	// 创建 HTTP 客户端（校验自定义 ApiHost / ProxyURL 防 SSRF）
	proxyRawURL := ""
	if t.ProxyURL != "" && t.ApiHost == "" {
		proxyRawURL = t.ProxyURL
	}
	client, err := newSafeProxyOrDirectClient(apiURL, proxyRawURL, 30*time.Second)
	if err != nil {
		return nil, err
	}

	resp, err := client.Post(apiURL, "application/x-www-form-urlencoded", bytes.NewBufferString(data.Encode()))
	if err != nil {
		return nil, err
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			// 忽略关闭错误
		}
	}(resp.Body)

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSafeResponseBytes))
	if err != nil {
		return nil, err
	}

	var r telegramResponse
	err = json.Unmarshal(body, &r)
	if err != nil {
		return body, err
	}

	if !r.Ok {
		return body, fmt.Errorf("telegram api error: %s", r.Description)
	}

	return body, nil
}

// SendMessageText 发送文本消息
func (t *Telegram) SendMessageText(text string) ([]byte, error) {
	params := map[string]interface{}{
		"chat_id":                  t.ChatID,
		"text":                     text,
		"disable_web_page_preview": "true",
	}

	return t.Request(params)
}

// SendMessageMarkdown 发送Markdown格式消息
func (t *Telegram) SendMessageMarkdown(text string) ([]byte, error) {
	params := map[string]interface{}{
		"chat_id":                  t.ChatID,
		"text":                     text,
		"parse_mode":               "Markdown",
		"disable_web_page_preview": "true",
	}

	return t.Request(params)
}

// SendMessageHTML 发送HTML格式消息
func (t *Telegram) SendMessageHTML(text string) ([]byte, error) {
	params := map[string]interface{}{
		"chat_id":                  t.ChatID,
		"text":                     text,
		"parse_mode":               "HTML",
		"disable_web_page_preview": "true",
	}

	return t.Request(params)
}

func (t *Telegram) getAPIURL() string {
	// 自定义 API 地址优先级最高
	if t.ApiHost != "" {
		return fmt.Sprintf("%s/bot%s/sendMessage", t.ApiHost, t.BotToken)
	}
	return fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", t.BotToken)
}
