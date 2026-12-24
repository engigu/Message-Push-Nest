package message

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type gotifyResponse struct {
	Id        int    `json:"id"`
	Message   string `json:"message"`
	ErrorCode int    `json:"errorCode"`
}

type Gotify struct {
	Url      string
	Token    string
	Priority int
}

func (g *Gotify) Request(title, content string) ([]byte, error) {
	// Construct the URL with token
	u, err := url.Parse(fmt.Sprintf("%s/message", g.Url))
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("token", g.Token)
	u.RawQuery = q.Encode()

	data := map[string]interface{}{
		"title":    title,
		"message":  content,
		"priority": g.Priority,
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", u.String(), bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	body, statusCode, err := doSafeHTTPRequest(req, defaultSafeHTTPTimeout)
	if err != nil {
		return nil, err
	}

	var r gotifyResponse
	err = json.Unmarshal(body, &r)
	if err != nil {
		return nil, fmt.Errorf("gotify invalid response (status %d)", statusCode)
	}

	if r.Id == 0 {
		return nil, fmt.Errorf("gotify response error (status %d, errorCode %d)", statusCode, r.ErrorCode)
	}

	return body, nil
}
