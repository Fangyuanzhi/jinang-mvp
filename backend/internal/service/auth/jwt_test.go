package auth

import (
	"testing"

	"github.com/jinang/mvp-backend/internal/config"
)

func TestJWTSignAndParse(t *testing.T) {
	j := NewJWTService(config.AppConfig{JWTSecret: "test-secret", JWTTTLHours: 1})

	tok, jti, err := j.Sign(42, "13800000000", "oABC")
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if tok == "" || jti == "" {
		t.Fatal("empty token or jti")
	}

	c, err := j.Parse(tok)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if c.UID != 42 || c.Phone != "13800000000" || c.WxOpenID != "oABC" || c.JTI != jti {
		t.Fatalf("claims mismatch: %+v", c)
	}
}

func TestJWTParseRejectsBad(t *testing.T) {
	j := NewJWTService(config.AppConfig{JWTSecret: "test-secret", JWTTTLHours: 1})
	if _, err := j.Parse("not.a.jwt"); err == nil {
		t.Fatal("expected error for bogus token")
	}

	// token signed with a different secret must fail
	other := NewJWTService(config.AppConfig{JWTSecret: "different", JWTTTLHours: 1})
	tok, _, _ := other.Sign(1, "p", "")
	if _, err := j.Parse(tok); err == nil {
		t.Fatal("expected error for token signed with wrong secret")
	}
}
