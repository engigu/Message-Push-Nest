package v1

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestSendWayTestEndpointBlocksSSRFForNonAdmin(t *testing.T) {
	f := newSecurityTestFixture(t)

	var hits int32
	internalSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("INTERNAL_METADATA_SECRET"))
	}))
	defer internalSrv.Close()

	tests := []struct {
		name     string
		wayType  string
		authJSON string
	}{
		{"gotify_loopback", "Gotify", `{"url":"` + internalSrv.URL + `","token":"tk"}`},
		{"ntfy_loopback", "Ntfy", `{"url":"` + internalSrv.URL + `","topic":"tp"}`},
		{"pushme_loopback", "PushMe", `{"url":"` + internalSrv.URL + `","push_key":"pk"}`},
		{"bark_loopback", "Bark", `{"push_key":"` + internalSrv.URL + `/key"}`},
		{"gotify_metadata", "Gotify", `{"url":"http://169.254.169.254/latest/meta-data","token":"tk"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			payload, _ := json.Marshal(map[string]string{
				"name": "ssrf-probe",
				"type": tc.wayType,
				"auth": tc.authJSON,
			})
			w, resp := f.exec(http.MethodPost, "/api/v1/sendways/test", f.userAToken, "", string(payload))
			if resp.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 SSRF block for %s, got code=%d body=%s", tc.name, resp.Code, w.Body.String())
			}
			if strings.Contains(w.Body.String(), "INTERNAL_METADATA_SECRET") {
				t.Fatalf("response leaked internal server body: %s", w.Body.String())
			}
		})
	}

	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("expected 0 internal HTTP requests, got %d", got)
	}
}
