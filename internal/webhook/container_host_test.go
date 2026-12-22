package webhook

import (
	"strings"
	"testing"
)

func TestContainerWebhookLoopbackHost(t *testing.T) {
	secret := strings.Repeat("a", 32)
	if err := Validate("http://host.docker.internal:8082/hook", secret); err == nil {
		t.Fatal("container host accepted outside container mode")
	}
	t.Setenv("GRAMRIFT_CONTAINER_MODE", "true")
	if err := Validate("http://host.docker.internal:8082/hook", secret); err != nil {
		t.Fatalf("container host rejected in container mode: %v", err)
	}
	if err := Validate("http://example.com/hook", secret); err == nil {
		t.Fatal("public plain HTTP accepted in container mode")
	}
}
