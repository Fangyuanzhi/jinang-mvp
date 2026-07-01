package auth

import (
	"context"
	"log"

	"github.com/jinang/mvp-backend/internal/config"
)

// NewSMSProvider selects a carrier by config. With no credentials it falls back
// to DevLogProvider which logs the code — safe for local dev, never sends.
func NewSMSProvider(cfg config.SMSConfig) SMSProvider {
	switch cfg.Provider {
	case "aliyun":
		return newAliyunSMSProvider(cfg)
	case "tencent":
		return newTencentSMSProvider(cfg)
	default:
		return &DevLogProvider{}
	}
}

// DevLogProvider is the no-op carrier used in dev: it prints the code instead of sending.
type DevLogProvider struct{}

func (d *DevLogProvider) Send(_ context.Context, phone, code string) error {
	log.Printf("[SMS/dev] phone=%s code=%s", phone, code)
	return nil
}
