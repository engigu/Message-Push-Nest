package message

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestChannelsBlockLoopbackSSRF(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("INTERNAL_SECRET_DATA"))
	}))
	defer srv.Close()

	t.Run("custom", func(t *testing.T) {
		cw := &CustomWebhook{}
		if _, err := cw.Request(srv.URL, `{"msg":"hi"}`, nil); err == nil {
			t.Fatal("expected SSRF error for CustomWebhook")
		}
	})

	t.Run("gotify", func(t *testing.T) {
		g := &Gotify{Url: srv.URL, Token: "tk"}
		if _, err := g.Request("t", "c"); err == nil {
			t.Fatal("expected SSRF error for Gotify")
		}
	})

	t.Run("ntfy", func(t *testing.T) {
		n := &Ntfy{Url: srv.URL, Topic: "topic"}
		if _, err := n.Request("t", "c"); err == nil {
			t.Fatal("expected SSRF error for Ntfy")
		}
	})

	t.Run("pushme", func(t *testing.T) {
		p := &PushMe{URL: srv.URL, PushKey: "pk"}
		if _, err := p.Request("t", "c"); err == nil {
			t.Fatal("expected SSRF error for PushMe")
		}
	})

	t.Run("bark", func(t *testing.T) {
		b := &Bark{PushKey: srv.URL + "/key"}
		if _, err := b.Request("t", "c"); err == nil {
			t.Fatal("expected SSRF error for Bark")
		}
	})

	t.Run("telegram_apihost", func(t *testing.T) {
		tg := &Telegram{BotToken: "123:abc", ChatID: "1", ApiHost: srv.URL}
		if _, err := tg.SendMessageText("hi"); err == nil {
			t.Fatal("expected SSRF error for Telegram ApiHost")
		}
	})

	t.Run("telegram_proxy", func(t *testing.T) {
		tg := &Telegram{BotToken: "123:abc", ChatID: "1", ProxyURL: srv.URL}
		if _, err := tg.SendMessageText("hi"); err == nil {
			t.Fatal("expected SSRF error for Telegram ProxyURL")
		}
	})

	t.Run("qywxapp_apihost", func(t *testing.T) {
		q := &QyWeiXinApp{CorpID: "c", AgentID: "1", Secret: "s", ApiHost: srv.URL}
		if _, _, err := q.requestNewToken(); err == nil {
			t.Fatal("expected SSRF error for QyWeiXinApp ApiHost")
		}
	})

	t.Run("qywxapp_proxy", func(t *testing.T) {
		q := &QyWeiXinApp{CorpID: "c", AgentID: "1", Secret: "s", ProxyURL: srv.URL}
		if _, _, err := q.requestNewToken(); err == nil {
			t.Fatal("expected SSRF error for QyWeiXinApp ProxyURL")
		}
	})

	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("expected 0 requests reaching local server, got %d", got)
	}
}
