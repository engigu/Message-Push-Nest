package message

import (
	"bytes"
	"net/http"
	"strings"
	"time"
)

type CustomWebhook struct {
	Webhook string
	Header  map[string]string
	Body    string
}

func (cw *CustomWebhook) ParseHeaders(headerStr string) map[string]string {
	headers := make(map[string]string)
	if headerStr == "" {
		return headers
	}
	lines := strings.Split(headerStr, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			headers[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return headers
}

func (cw *CustomWebhook) Request(url string, msg string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequest("POST", url, bytes.NewBuffer([]byte(msg)))
	if err != nil {
		return nil, err
	}

	// 设置默认 Content-Type 为 application/json，如果用户没有提供的话
	req.Header.Set("Content-Type", "application/json")

	// 设置自定义 Header
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	body, _, err := doSafeHTTPRequest(req, 5*time.Second)
	return body, err
}
