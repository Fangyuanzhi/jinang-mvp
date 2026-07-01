package auth

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/jinang/mvp-backend/internal/config"
)

const (
	keyCode     = "sms:code:%s"      // phone -> code, TTL = code ttl
	keyPhoneLock = "sms:lock:%s"     // phone -> 1, TTL = send interval
	keyIPCount   = "sms:ip:%s"       // ip -> counter, TTL = 24h
)

const (
	ipQuotaPerDay = 10
	codeTTLDefault = 5 * time.Minute
	phoneLockDefault = 60 * time.Second
	ipWindowDefault = 24 * time.Hour
)

// smsCodeService implements SMSCodeService on Redis with per-phone and per-IP limits.
type smsCodeService struct {
	rdb       *redis.Client
	provider  SMSProvider
	codeTTL   time.Duration
	phoneLock time.Duration
	ipWindow  time.Duration
}

// NewSMSCodeService builds the code service. ttl/interval come from config (zero => default).
func NewSMSCodeService(rdb *redis.Client, provider SMSProvider, cfg config.SMSConfig) SMSCodeService {
	codeTTL := time.Duration(cfg.CodeTTLMinutes) * time.Minute
	if codeTTL <= 0 {
		codeTTL = codeTTLDefault
	}
	phoneLock := time.Duration(cfg.CodeSendIntervalSecs) * time.Second
	if phoneLock <= 0 {
		phoneLock = phoneLockDefault
	}
	return &smsCodeService{
		rdb:       rdb,
		provider:  provider,
		codeTTL:   codeTTL,
		phoneLock: phoneLock,
		ipWindow:  ipWindowDefault,
	}
}

func (s *smsCodeService) Send(ctx context.Context, phone, ip string) error {
	if phone == "" {
		return bizError(CodeInvalidInput, "手机号不能为空")
	}
	// per-phone: 1 per phoneLock
	locked, err := s.rdb.SetNX(ctx, fmt.Sprintf(keyPhoneLock, phone), 1, s.phoneLock).Result()
	if err != nil {
		return fmt.Errorf("phone lock: %w", err)
	}
	if !locked {
		return bizError(CodeSmsTooFrequent, "请稍后再试")
	}
	// per-IP: <= ipQuotaPerDay per 24h
	ipKey := fmt.Sprintf(keyIPCount, ip)
	n, err := s.rdb.Incr(ctx, ipKey).Result()
	if err != nil {
		return fmt.Errorf("ip count: %w", err)
	}
	if n == 1 {
		_ = s.rdb.Expire(ctx, ipKey, s.ipWindow).Err()
	}
	if n > ipQuotaPerDay {
		return bizError(CodeSmsIpQuota, "当日发送次数过多")
	}
	code, err := genCode()
	if err != nil {
		return err
	}
	if err := s.provider.Send(ctx, phone, code); err != nil {
		return err
	}
	if err := s.rdb.Set(ctx, fmt.Sprintf(keyCode, phone), code, s.codeTTL).Err(); err != nil {
		return fmt.Errorf("store code: %w", err)
	}
	return nil
}

func (s *smsCodeService) Verify(ctx context.Context, phone, code string) error {
	stored, err := s.rdb.Get(ctx, fmt.Sprintf(keyCode, phone)).Result()
	if err == redis.Nil {
		return bizError(CodeSmsCodeExpired, "验证码已过期，请重新获取")
	}
	if err != nil {
		return err
	}
	if stored != code {
		return bizError(CodeSmsCodeWrong, "验证码错误")
	}
	_ = s.rdb.Del(ctx, fmt.Sprintf(keyCode, phone)).Err()
	return nil
}

func genCode() (string, error) {
	var n [3]byte // 24 bits -> 6-digit base10 modulo
	if _, err := rand.Read(n[:]); err != nil {
		return "", err
	}
	v := uint32(n[0])<<16 | uint32(n[1])<<8 | uint32(n[2])
	return fmt.Sprintf("%06d", v%1000000), nil
}
