package instagram

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/gorilla/websocket"
)

// EgressProxy returns the optional outbound HTTP(S) proxy configured through
// GRAMRIFT_PROXY. The interactive browser and every Instagram API, media and
// WebSocket transport use it so a session keeps one consistent egress address.
func EgressProxy() (*url.URL, error) {
	raw := strings.TrimSpace(os.Getenv("GRAMRIFT_PROXY"))
	if raw == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.Opaque != "" || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("GRAMRIFT_PROXY must be an http(s) proxy URL such as http://host:3128")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, errors.New("GRAMRIFT_PROXY must use http or https")
	}
	return u, nil
}

func ValidateEgressProxy() error {
	_, err := EgressProxy()
	return err
}

func EgressProxyConfigured() bool {
	return strings.TrimSpace(os.Getenv("GRAMRIFT_PROXY")) != ""
}

func egressProxyFunc() func(*http.Request) (*url.URL, error) {
	if !EgressProxyConfigured() {
		return http.ProxyFromEnvironment
	}
	u, err := EgressProxy()
	if err != nil {
		return func(*http.Request) (*url.URL, error) { return nil, err }
	}
	return http.ProxyURL(u)
}

func EgressHTTPTransport() *http.Transport {
	tr, ok := http.DefaultTransport.(*http.Transport)
	if ok {
		tr = tr.Clone()
	} else {
		tr = &http.Transport{}
	}
	tr.Proxy = egressProxyFunc()
	return tr
}

func ApplyEgressProxy(tr *http.Transport) *http.Transport {
	if tr != nil {
		tr.Proxy = egressProxyFunc()
	}
	return tr
}

func egressChromeOptions() []chromedp.ExecAllocatorOption {
	if !EgressProxyConfigured() {
		return nil
	}
	p, err := EgressProxy()
	if err != nil {
		return nil
	}
	// Chrome's --proxy-server ignores URL credentials. Authenticated proxies
	// prompt interactively; unattended deployments should allow the host IP.
	return []chromedp.ExecAllocatorOption{chromedp.ProxyServer(p.Scheme + "://" + p.Host)}
}

func egressWebsocketDialer(timeout time.Duration) *websocket.Dialer {
	d := *websocket.DefaultDialer
	if timeout > 0 {
		d.HandshakeTimeout = timeout
	}
	d.Proxy = egressProxyFunc()
	return &d
}
