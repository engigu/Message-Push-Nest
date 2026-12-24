package message

import (
	"errors"
	"io"
	"message-nest/pkg/util"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

const (
	defaultSafeHTTPTimeout = 10 * time.Second
	maxSafeResponseBytes   = 1 << 20 // 1MB
)

func doSafeHTTPRequest(req *http.Request, timeout time.Duration) ([]byte, int, error) {
	if err := util.ValidateSafeURL(req.URL.String()); err != nil {
		return nil, 0, err
	}
	if timeout <= 0 {
		timeout = defaultSafeHTTPTimeout
	}
	client := util.NewSafeHTTPClient(timeout)
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSafeResponseBytes))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

// newSafeProxyOrDirectClient 创建带 SSRF 防护的 HTTP 客户端（直连校验目标 URL，代理校验代理 URL）。
func newSafeProxyOrDirectClient(targetURL, proxyRawURL string, timeout time.Duration) (*http.Client, error) {
	if timeout <= 0 {
		timeout = defaultSafeHTTPTimeout
	}
	if proxyRawURL == "" {
		if err := util.ValidateSafeURL(targetURL); err != nil {
			return nil, err
		}
		return util.NewSafeHTTPClient(timeout), nil
	}

	if err := util.ValidateSafeProxyURL(proxyRawURL); err != nil {
		return nil, err
	}
	proxyURL, err := url.Parse(proxyRawURL)
	if err != nil {
		return nil, err
	}

	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("stopped after 5 redirects")
			}
			return util.ValidateSafeURL(req.URL.String())
		},
	}

	if strings.HasPrefix(strings.ToLower(proxyRawURL), "socks5") {
		var auth *proxy.Auth
		if proxyURL.User != nil {
			password, _ := proxyURL.User.Password()
			auth = &proxy.Auth{
				User:     proxyURL.User.Username(),
				Password: password,
			}
		}
		baseDialer := &net.Dialer{
			Timeout:   timeout,
			KeepAlive: 30 * time.Second,
		}
		dialer, err := proxy.SOCKS5("tcp", proxyURL.Host, auth, baseDialer)
		if err != nil {
			return nil, err
		}
		contextDialer, ok := dialer.(proxy.ContextDialer)
		if !ok {
			return nil, errors.New("failed to convert to ContextDialer")
		}
		client.Transport = &http.Transport{
			DialContext: contextDialer.DialContext,
		}
	} else {
		client.Transport = &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		}
	}

	return client, nil
}
