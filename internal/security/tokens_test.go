package security

import (
	"testing"
	"time"
)

func TestGenerateAndParse(t *testing.T) {
	raw, err := Generate(12, 34, "access", time.Minute, "a-secret-that-is-long-enough")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(raw, "a-secret-that-is-long-enough", "access")
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID != 12 || c.TenantID != 34 {
		t.Fatalf("unexpected claims: %+v", c)
	}
	if _, err := Parse(raw, "wrong-secret", "access"); err == nil {
		t.Fatal("expected signature validation failure")
	}
	if _, err := Parse(raw, "a-secret-that-is-long-enough", "refresh"); err == nil {
		t.Fatal("expected token type validation failure")
	}
}
