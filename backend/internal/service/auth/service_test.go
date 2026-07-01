package auth

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/glebarez/sqlite"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/config"
	"github.com/jinang/mvp-backend/internal/model"
)

// stubWX returns a fixed OpenID for both MP and H5 flows.
type stubWX struct{ openid, unionid string }

func (s *stubWX) Code2Session(context.Context, string) (string, string, string, error) {
	return s.openid, "sk", s.unionid, nil
}
func (s *stubWX) QrCode(context.Context) (string, string, error)        { return "state1", "https://x", nil }
func (s *stubWX) Callback(context.Context, string) (string, string, error) { return s.openid, s.unionid, nil }

// stubSMS always verifies successfully.
type stubSMS struct{}

func (stubSMS) Send(context.Context, string, string) error  { return nil }
func (stubSMS) Verify(context.Context, string, string) error { return nil }

func newTestService(t *testing.T) (AuthService, *gorm.DB, *miniredis.Miniredis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Contact{}, &model.CalendarNode{}, &model.Pouch{}, &model.ShareLog{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	cfg := &config.Config{Pouch: config.PouchConfig{NewUserFreeQuota: 3}}
	jwt := NewJWTService(config.AppConfig{JWTSecret: "test", JWTTTLHours: 1})
	svc := New(db, rdb, jwt, &stubWX{openid: "oABC"}, &stubWX{openid: "oABC"}, stubSMS{}, cfg, zap.NewNop())
	return svc, db, mr
}

func TestLoginByWeChatMPFindOrCreate(t *testing.T) {
	svc, db, mr := newTestService(t)
	defer mr.Close()
	ctx := context.Background()

	r1, err := svc.LoginByWeChatMP(ctx, "code1")
	if err != nil {
		t.Fatalf("login1: %v", err)
	}
	if r1.Profile.WxOpenID != "oABC" || !r1.Profile.WxBound {
		t.Fatalf("profile: %+v", r1.Profile)
	}
	r2, err := svc.LoginByWeChatMP(ctx, "code2")
	if err != nil {
		t.Fatalf("login2: %v", err)
	}
	if r2.Profile.ID != r1.Profile.ID {
		t.Fatal("returning login should reuse the same user")
	}
	var n int64
	db.Model(&model.User{}).Where("wx_open_id = ?", "oABC").Count(&n)
	if n != 1 {
		t.Fatalf("expected 1 user, got %d", n)
	}
}

func TestBindPhoneMergesExistingAccount(t *testing.T) {
	svc, db, mr := newTestService(t)
	defer mr.Close()
	ctx := context.Background()

	// 1) phone-only user with a contact.
	phone := "13800000000"
	phoneUser := model.User{Phone: &phone, Status: 1, FreeQuota: 3, InviteCode: "P0000001"}
	if err := db.Create(&phoneUser).Error; err != nil {
		t.Fatal(err)
	}
	contact := model.Contact{UserID: phoneUser.ID, Name: "Alice", Birthday: "1990-01-01"}
	if err := db.Create(&contact).Error; err != nil {
		t.Fatal(err)
	}

	// 2) wx-only user logs in.
	wxRes, err := svc.LoginByWeChatMP(ctx, "code")
	if err != nil {
		t.Fatalf("wx login: %v", err)
	}
	wxUID := wxRes.Profile.ID

	// 3) wx user binds the SAME phone -> must merge phoneUser into wxUser.
	p, err := svc.BindPhone(ctx, wxUID, "13800000000", "123456")
	if err != nil {
		t.Fatalf("bind: %v", err)
	}
	if p.Phone != "13800000000" {
		t.Fatalf("phone not bound: %+v", p)
	}

	// contact must now belong to the wx user (re-parented).
	var got model.Contact
	if err := db.Where("user_id = ?", wxUID).First(&got).Error; err != nil {
		t.Fatalf("contact not reparented: %v", err)
	}
	if got.Name != "Alice" {
		t.Fatalf("unexpected contact: %+v", got)
	}
	// original phone-only user must be deactivated (status=0).
	var old model.User
	db.First(&old, phoneUser.ID)
	if old.Status != 0 {
		t.Fatalf("expected old user status=0, got %d", old.Status)
	}
	// exactly one active user with that phone remains.
	var active int64
	db.Model(&model.User{}).Where("phone = ? AND status = 1", "13800000000").Count(&active)
	if active != 1 {
		t.Fatalf("expected 1 active user with phone, got %d", active)
	}
}

func TestLogoutBlacklistsToken(t *testing.T) {
	svc, _, mr := newTestService(t)
	defer mr.Close()
	ctx := context.Background()

	res, err := svc.LoginByWeChatMP(ctx, "code")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Logout(ctx, res.Token); err != nil {
		t.Fatal(err)
	}
	// JTI must be in the blacklist.
	c, err := svc.(*service).jwt.Parse(res.Token)
	if err != nil {
		t.Fatal(err)
	}
	if !svc.(*service).IsRevoked(ctx, c.JTI) {
		t.Fatal("token jti not blacklisted after logout")
	}
}
