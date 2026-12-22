package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func clearListenerEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"GRAMRIFT_CONTAINER_MODE", "GRAMRIFT_ADDR", "APP_HOST", "APP_PORT", "APP_PUBLIC_URL"} {
		t.Setenv(key, "")
	}
}

func validContainerSettings(host string) Settings {
	return Settings{Host: host, Port: 18743, Auth: "admin:" + strings.Repeat("a", 64), UIEnabled: true}
}

func TestContainerModeListenerPolicy(t *testing.T) {
	t.Run("native loopback accepted", func(t *testing.T) {
		clearListenerEnv(t)
		t.Setenv("APP_HOST", "127.0.0.1")
		t.Setenv("APP_PORT", "18743")
		addr, err := localAddr()
		if err != nil || addr != "127.0.0.1:18743" {
			t.Fatalf("native loopback localAddr = %q, err=%v", addr, err)
		}
		if err := validContainerSettings("127.0.0.1").Validate(); err != nil {
			t.Fatalf("native loopback settings rejected: %v", err)
		}
	})

	t.Run("native wildcard rejected", func(t *testing.T) {
		clearListenerEnv(t)
		t.Setenv("APP_HOST", "0.0.0.0")
		t.Setenv("APP_PORT", "18743")
		if _, err := localAddr(); err == nil {
			t.Fatal("native mode accepted 0.0.0.0")
		}
		t.Setenv("APP_HOST", "")
		t.Setenv("GRAMRIFT_ADDR", "0.0.0.0:18743")
		if _, err := localAddr(); err == nil {
			t.Fatal("native mode accepted GRAMRIFT_ADDR 0.0.0.0")
		}
		if err := validContainerSettings("0.0.0.0").Validate(); err == nil {
			t.Fatal("native settings accepted 0.0.0.0")
		}
	})

	t.Run("container explicit internal binding accepted", func(t *testing.T) {
		clearListenerEnv(t)
		t.Setenv("GRAMRIFT_CONTAINER_MODE", "true")
		t.Setenv("APP_HOST", "0.0.0.0")
		t.Setenv("APP_PORT", "18743")
		addr, err := localAddr()
		if err != nil || addr != "0.0.0.0:18743" {
			t.Fatalf("container localAddr = %q, err=%v", addr, err)
		}
		if err := validContainerSettings("0.0.0.0").Validate(); err != nil {
			t.Fatalf("container settings rejected 0.0.0.0: %v", err)
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"Host":"0.0.0.0","Port":18743,"Auth":"admin:`+strings.Repeat("a", 64)+`","UIEnabled":true,"WebhookEvents":"message"}`), 0600); err != nil {
			t.Fatal(err)
		}
		m, err := OpenSettings(dir, validContainerSettings("0.0.0.0"))
		if err != nil || m.Get().Host != "0.0.0.0" {
			t.Fatalf("container persisted settings: %v", err)
		}
	})

	t.Run("container invalid or conflicting settings fail closed", func(t *testing.T) {
		clearListenerEnv(t)
		t.Setenv("GRAMRIFT_CONTAINER_MODE", "not-a-bool")
		if _, err := localAddr(); err == nil {
			t.Fatal("invalid container mode bool accepted")
		}
		if err := validContainerSettings("127.0.0.1").Validate(); err == nil {
			t.Fatal("invalid container mode bool accepted by settings validation")
		}

		clearListenerEnv(t)
		t.Setenv("GRAMRIFT_CONTAINER_MODE", "true")
		t.Setenv("APP_HOST", "192.168.1.20")
		t.Setenv("APP_PORT", "18743")
		if _, err := localAddr(); err == nil {
			t.Fatal("container mode accepted an arbitrary external host")
		}
		t.Setenv("APP_HOST", "")
		t.Setenv("GRAMRIFT_ADDR", "[::]:18743")
		if _, err := localAddr(); err == nil {
			t.Fatal("container mode accepted IPv6 wildcard")
		}
		if err := validContainerSettings("192.168.1.20").Validate(); err == nil {
			t.Fatal("container settings accepted arbitrary external host")
		}

		dir := t.TempDir()
		bad := `{"Host":"192.168.1.20","Port":18743,"Auth":"admin:` + strings.Repeat("a", 64) + `","UIEnabled":true,"WebhookEvents":"message"}`
		if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := OpenSettings(dir, validContainerSettings("0.0.0.0")); err == nil {
			t.Fatal("persisted arbitrary external host accepted in container mode")
		}

		dir2 := t.TempDir()
		m, err := OpenSettings(dir2, validContainerSettings("0.0.0.0"))
		if err != nil {
			t.Fatal(err)
		}
		in := SettingsInput{Host: "10.0.0.5", Port: 18743, UIEnabled: true, WebhookEvents: []string{"message"}}
		if _, err := m.Update(in, "0.0.0.0:18743"); err == nil {
			t.Fatal("dashboard setting accepted arbitrary external host")
		}
		if m.Get().Host != "0.0.0.0" {
			t.Fatalf("failed dashboard update changed host to %q", m.Get().Host)
		}
	})

	t.Run("container mode does not enable public URL trust", func(t *testing.T) {
		clearListenerEnv(t)
		t.Setenv("GRAMRIFT_CONTAINER_MODE", "true")
		t.Setenv("APP_HOST", "0.0.0.0")
		t.Setenv("APP_PORT", "18743")
		if os.Getenv("APP_PUBLIC_URL") != "" {
			t.Fatal("public URL implicitly set")
		}
		u, err := publicURL(os.Getenv("APP_PUBLIC_URL"))
		if err != nil || u != nil {
			t.Fatalf("unexpected implicit public URL: %v %v", u, err)
		}
		r := httptest.NewRequest("POST", "http://127.0.0.1:18743/send/message", nil)
		r.RemoteAddr = "127.0.0.1:12345"
		r.Header.Set("X-Forwarded-Proto", "https")
		r.Header.Set("Origin", "http://127.0.0.1:18743")
		if !permittedHost(r) {
			t.Fatal("loopback host should remain permitted")
		}
		if sameOrigin(r) != true {
			t.Fatal("same-origin loopback request rejected")
		}
		r2 := httptest.NewRequest("POST", "http://gateway.example.test/send/message", nil)
		r2.RemoteAddr = "127.0.0.1:12345"
		r2.Header.Set("X-Forwarded-Proto", "https")
		if permittedHost(r2) {
			t.Fatal("public host permitted without explicit APP_PUBLIC_URL")
		}
		r3 := httptest.NewRequest("POST", "http://127.0.0.1:18743/login", nil)
		r3.Header.Set("Origin", "https://evil.example")
		if sameOrigin(r3) {
			t.Fatal("cross-origin mutation permitted in container mode")
		}
	})

	t.Run("existing security restrictions remain active", func(t *testing.T) {
		clearListenerEnv(t)
		t.Setenv("GRAMRIFT_CONTAINER_MODE", "true")
		accounts, err := parseAuth("admin:" + strings.Repeat("b", 64))
		if err != nil {
			t.Fatal(err)
		}
		h := basicMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(204)
		}), accounts)
		r := httptest.NewRequest("POST", "http://127.0.0.1:18743/app/settings", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 401 || w.Header().Get("WWW-Authenticate") == "" {
			t.Fatalf("unauthenticated container request = %d", w.Code)
		}
		r.SetBasicAuth("admin", strings.Repeat("b", 64))
		r.Header.Set("Origin", "http://evil.example")
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("cross-origin authenticated request = %d", w.Code)
		}
		r.Header.Del("Origin")
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 204 {
			t.Fatalf("authenticated same-origin request = %d", w.Code)
		}
		health := httptest.NewRequest("GET", "http://127.0.0.1:18743/health", nil)
		w = httptest.NewRecorder()
		h.ServeHTTP(w, health)
		if w.Code != 204 {
			t.Fatalf("health request = %d", w.Code)
		}
	})
}
