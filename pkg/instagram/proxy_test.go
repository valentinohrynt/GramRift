package instagram

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEgressProxyValidationAndTransports(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("HTTP_PROXY", "")
	t.Setenv("GRAMRIFT_PROXY", "")
	if EgressProxyConfigured() || ValidateEgressProxy() != nil {
		t.Fatal("empty proxy should be valid and unconfigured")
	}
	req, _ := http.NewRequest("GET", "https://www.instagram.com/", nil)
	if p, e := EgressHTTPTransport().Proxy(req); e != nil || p != nil {
		t.Fatalf("unexpected default proxy: %v %v", p, e)
	}
	for _, bad := range []string{"ftp://127.0.0.1:21", "http://", "http://127.0.0.1:3128/path", "socks5://", "http://127.0.0.1:3128?x=1"} {
		t.Setenv("GRAMRIFT_PROXY", bad)
		if ValidateEgressProxy() == nil {
			t.Fatalf("invalid proxy accepted: %q", bad)
		}
		if p, e := EgressHTTPTransport().Proxy(req); e == nil {
			t.Fatalf("invalid proxy %q fell back to direct routing: %v", bad, p)
		}
		if _, e := NewClient(Session{Cookies: map[string]string{"sessionid": "a", "csrftoken": "b", "ds_user_id": "1"}, AccountID: "1"}, DefaultProfile); e != nil {
			t.Fatalf("client setup with invalid proxy should still be testable: %v", e)
		}
	}
	t.Setenv("GRAMRIFT_PROXY", "http://user:pass@127.0.0.1:3128")
	u, e := EgressProxy()
	if e != nil || u == nil || u.Host != "127.0.0.1:3128" || u.User == nil {
		t.Fatalf("valid proxy: %v %v", u, e)
	}
	p, e := EgressHTTPTransport().Proxy(req)
	if e != nil || p == nil || p.Host != "127.0.0.1:3128" || p.User == nil {
		t.Fatalf("HTTP transport proxy: %v %v", p, e)
	}
	client, e := NewClient(Session{Cookies: map[string]string{"sessionid": "a", "csrftoken": "b", "ds_user_id": "1"}, AccountID: "1"}, DefaultProfile)
	if e != nil {
		t.Fatalf("client setup: %v", e)
	}
	p, e = client.http.Transport.(*http.Transport).Proxy(req)
	if e != nil || p == nil || p.Host != "127.0.0.1:3128" {
		t.Fatalf("client transport proxy: %v %v", p, e)
	}
	if opts := egressChromeOptions(); len(opts) != 1 {
		t.Fatalf("expected one Chrome proxy option, got %d", len(opts))
	}
	d := egressWebsocketDialer(5 * time.Second)
	p, e = d.Proxy(req)
	if e != nil || p == nil || p.Host != "127.0.0.1:3128" || d.HandshakeTimeout != 5*time.Second {
		t.Fatalf("websocket proxy: %v %v", p, e)
	}
	t.Setenv("GRAMRIFT_PROXY", "socks5h://127.0.0.1:1080")
	u, e = EgressProxy()
	if e != nil || u == nil || u.Scheme != "socks5h" {
		t.Fatalf("valid socks proxy: %v %v", u, e)
	}
	if got := egressChromeProxyAddress(u); got != "socks5://127.0.0.1:1080" {
		t.Fatalf("Chrome socks address: %q", got)
	}
	p, e = EgressHTTPTransport().Proxy(req)
	if e != nil || p == nil || p.Scheme != "socks5h" || p.Host != "127.0.0.1:1080" {
		t.Fatalf("socks HTTP transport: %v %v", p, e)
	}
	p, e = egressWebsocketDialer(0).Proxy(req)
	if e != nil || p == nil || p.Scheme != "socks5h" || p.Host != "127.0.0.1:1080" {
		t.Fatalf("socks websocket transport: %v %v", p, e)
	}
}

func TestEgressProxyRoutesHTTPRequest(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("HTTP_PROXY", "")
	seen := ""
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.RequestURI
		w.WriteHeader(http.StatusNoContent)
	}))
	defer proxy.Close()
	t.Setenv("GRAMRIFT_PROXY", proxy.URL)
	client := &http.Client{Transport: EgressHTTPTransport(), Timeout: 5 * time.Second}
	req, _ := http.NewRequest("GET", "http://example.invalid/ping", nil)
	res, e := client.Do(req)
	if e != nil || res == nil || res.StatusCode != http.StatusNoContent {
		t.Fatalf("proxy request: %v %v", res, e)
	}
	res.Body.Close()
	if seen != "http://example.invalid/ping" {
		t.Fatalf("proxy received %q", seen)
	}
}
