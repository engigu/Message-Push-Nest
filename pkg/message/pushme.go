package message

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type PushMe struct {
	PushKey string
	URL     string
	Date    string
	Type    string
}

func (p *PushMe) Request(title, content string) (string, error) {
	apiURL := p.URL
	if apiURL == "" {
		apiURL = "https://push.i-i.me/"
	}

	data := url.Values{}
	data.Set("push_key", p.PushKey)
	data.Set("title", title)
	data.Set("content", content)
	if p.Date != "" {
		data.Set("date", p.Date)
	}
	if p.Type != "" {
		data.Set("type", p.Type)
	}

	req, err := http.NewRequest("POST", apiURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	body, statusCode, err := doSafeHTTPRequest(req, defaultSafeHTTPTimeout)
	if err != nil {
		return "", err
	}

	if statusCode == http.StatusOK && string(body) == "success" {
		return string(body), nil
	}

	return "", fmt.Errorf("PushMe response error (status %d)", statusCode)
}
