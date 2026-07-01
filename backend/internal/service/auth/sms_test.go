package auth

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/jinang/mvp-backend/internal/config"
)

func newTestSMSCode(t *testing.T) (SMSCodeService, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return NewSMSCodeService(rdb, &DevLogProvider{}, config.SMSConfig{
		CodeTTLMinutes:       5,
		CodeSendIntervalSecs: 60,
	}), mr
}

func TestSmsPerPhoneRateLimit(t *testing.T) {
	svc, mr := newTestSMSCode(t)
	defer mr.Close()
	ctx := context.Background()

	if err := svc.Send(ctx, "13800000000", "1.2.3.4"); err != nil {
		t.Fatalf("first send: %v", err)
	}
	err := svc.Send(ctx, "13800000000", "1.2.3.4")
	if b, ok := IsBizError(err); !ok || b.Code != CodeSmsTooFrequent {
		t.Fatalf("expected CodeSmsTooFrequent, got %v", err)
	}
}

func TestSmsPerIPQuota(t *testing.T) {
	svc, mr := newTestSMSCode(t)
	defer mr.Close()
	ctx := context.Background()

	// 10 different phones from the same IP are fine.
	for i := 0; i < 10; i++ {
		phone := "1390000" + numStr(i)
		if err := svc.Send(ctx, phone, "9.9.9.9"); err != nil {
			t.Fatalf("send %d: %v", i, err)
		}
	}
	// 11th from the same IP must be rejected with CodeSmsIpQuota.
	err := svc.Send(ctx, "13900000100", "9.9.9.9")
	if b, ok := IsBizError(err); !ok || b.Code != CodeSmsIpQuota {
		t.Fatalf("expected CodeSmsIpQuota, got %v", err)
	}
}

func TestSmsVerifyAndExpiry(t *testing.T) {
	svc, mr := newTestSMSCode(t)
	defer mr.Close()
	ctx := context.Background()

	if err := svc.Send(ctx, "13800000000", "1.2.3.4"); err != nil {
		t.Fatalf("send: %v", err)
	}
	// wrong code
	if err := svc.Verify(ctx, "13800000000", "000000"); err == nil {
		t.Fatal("expected error for wrong code")
	}
	// correct code: read it back from miniredis then verify
	stored, err := mr.Get("sms:code:13800000000")
	if err != nil {
		t.Fatalf("get stored code: %v", err)
	}
	if err := svc.Verify(ctx, "13800000000", stored); err != nil {
		t.Fatalf("verify: %v", err)
	}
	// code must be deleted after successful verify
	if err := svc.Verify(ctx, "13800000000", stored); err == nil {
		t.Fatal("expected error on reuse of consumed code")
	}
}

func numStr(i int) string {
	s := ""
	for n := i; n > 0; n /= 10 {
		s = string(rune('0'+n%10)) + s
	}
	if s == "" {
		s = "0"
	}
	for len(s) < 4 {
		s = "0" + s
	}
	return s
}
