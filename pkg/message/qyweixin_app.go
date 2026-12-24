package message

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"message-nest/models"
	"strconv"
	"time"
)

type qywxAppTokenResponse struct {
	Code        int    `json:"errcode"`
	Msg         string `json:"errmsg"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

type qywxAppSendResponse struct {
	Code int    `json:"errcode"`
	Msg  string `json:"errmsg"`
}

type QyWeiXinApp struct {
	WayID    string
	CorpID   string
	AgentID  string
	Secret   string
	ApiHost  string
	ProxyURL string
}

type tokenCache struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// GetToken 获取 access_token (优先从数据库 settings 表缓存获取)
func (q *QyWeiXinApp) GetToken() (string, error) {
	// 如果有缓存且未过期，直接返回
	if token, ok := q.getCachedToken(); ok {
		return token, nil
	}

	// 否则，请求微信 API 获取
	token, expiresIn, err := q.requestNewToken()
	if err != nil {
		return "", err
	}

	// 保存到数据库缓存
	q.saveCachedToken(token, expiresIn)
	return token, nil
}

// getCachedToken 从数据库中获取缓存的 token
func (q *QyWeiXinApp) getCachedToken() (string, bool) {
	if q.WayID == "" {
		return "", false
	}
	s, err := models.GetSettingByKey("qyweixin_app_token", q.WayID)
	if err != nil || s.Value == "" {
		return "", false
	}
	var cache tokenCache
	if err := json.Unmarshal([]byte(s.Value), &cache); err != nil {
		return "", false
	}
	// 提前 5 分钟失效
	if time.Now().Add(5 * time.Minute).After(cache.ExpiresAt) {
		return "", false
	}
	return cache.Token, true
}

// saveCachedToken 将 token 保存到数据库缓存
func (q *QyWeiXinApp) saveCachedToken(token string, expiresIn int) {
	if q.WayID == "" {
		return
	}
	cache := tokenCache{
		Token:     token,
		ExpiresAt: time.Now().Add(time.Duration(expiresIn) * time.Second),
	}
	bytes, err := json.Marshal(cache)
	if err != nil {
		return
	}

	models.DeleteSettingByKey("qyweixin_app_token", q.WayID)
	models.AddOneSetting(models.Settings{
		Section: "qyweixin_app_token",
		Key:     q.WayID,
		Value:   string(bytes),
	})
}

// requestNewToken 请求微信接口获取新 Token
func (q *QyWeiXinApp) requestNewToken() (string, int, error) {
	apiHost := "https://qyapi.weixin.qq.com"
	if q.ApiHost != "" {
		apiHost = q.ApiHost
	}
	apiURL := fmt.Sprintf("%s/cgi-bin/gettoken?corpid=%s&corpsecret=%s", apiHost, q.CorpID, q.Secret)

	proxyRawURL := ""
	if q.ProxyURL != "" && q.ApiHost == "" {
		proxyRawURL = q.ProxyURL
	}
	client, err := newSafeProxyOrDirectClient(apiURL, proxyRawURL, 30*time.Second)
	if err != nil {
		return "", 0, err
	}
	resp, err := client.Get(apiURL)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSafeResponseBytes))
	if err != nil {
		return "", 0, err
	}

	var r qywxAppTokenResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return "", 0, err
	}

	if r.Code != 0 {
		return "", 0, fmt.Errorf("qyweixin app gettoken err: %d - %s", r.Code, r.Msg)
	}

	if r.AccessToken == "" {
		return "", 0, errors.New("qyweixin app gettoken returned empty token")
	}

	return r.AccessToken, r.ExpiresIn, nil
}

// SendMessage 发送统一包装消息
func (q *QyWeiXinApp) SendMessage(toUser, toParty, toTag, msgType string, contentMap map[string]interface{}) ([]byte, error) {
	token, err := q.GetToken()
	if err != nil {
		return nil, err
	}

	apiHost := "https://qyapi.weixin.qq.com"
	if q.ApiHost != "" {
		apiHost = q.ApiHost
	}
	apiURL := fmt.Sprintf("%s/cgi-bin/message/send?access_token=%s", apiHost, token)

	agentID, _ := strconv.Atoi(q.AgentID)
	msg := map[string]interface{}{
		"touser":   toUser,
		"toparty":  toParty,
		"totag":    toTag,
		"msgtype":  msgType,
		"agentid":  agentID,
		"safe":     0,
		msgType:    contentMap,
	}

	b, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}

	proxyRawURL := ""
	if q.ProxyURL != "" && q.ApiHost == "" {
		proxyRawURL = q.ProxyURL
	}
	client, err := newSafeProxyOrDirectClient(apiURL, proxyRawURL, 30*time.Second)
	if err != nil {
		return nil, err
	}
	resp, err := client.Post(apiURL, "application/json", bytes.NewBuffer(b))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSafeResponseBytes))
	if err != nil {
		return nil, err
	}

	var r qywxAppSendResponse
	if err := json.Unmarshal(body, &r); err != nil {
		return body, err
	}

	if r.Code != 0 {
		return body, fmt.Errorf("qyweixin app send err: %d - %s", r.Code, r.Msg)
	}

	return body, nil
}

// SendTextMessage 发送文本消息
func (q *QyWeiXinApp) SendTextMessage(toUser, toParty, toTag, text string) ([]byte, error) {
	content := map[string]interface{}{
		"content": text,
	}
	return q.SendMessage(toUser, toParty, toTag, "text", content)
}

// SendMarkdownMessage 发送 Markdown 消息
func (q *QyWeiXinApp) SendMarkdownMessage(toUser, toParty, toTag, text string) ([]byte, error) {
	content := map[string]interface{}{
		"content": text,
	}
	return q.SendMessage(toUser, toParty, toTag, "markdown", content)
}
