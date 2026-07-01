package auth

import (
	"context"
	"fmt"
	"log"

	"github.com/jinang/mvp-backend/internal/config"
)

// tencentSMSProvider is a placeholder adapter for Tencent Cloud SMS.
// The interface slot is reserved; the v3 HMAC-SHA256 signer is intentionally
// not implemented here — switch provider to "aliyun" or fill this in before use.
type tencentSMSProvider struct {
	cfg config.SMSConfig
}

func newTencentSMSProvider(cfg config.SMSConfig) *tencentSMSProvider {
	return &tencentSMSProvider{cfg: cfg}
}

func (t *tencentSMSProvider) Send(ctx context.Context, phone, code string) error {
	if t.cfg.AccessKeyID == "" || t.cfg.AccessKeySecret == "" {
		log.Printf("[SMS/tencent-dev] phone=%s code=%s (credentials missing)", phone, code)
		return nil
	}
	return fmt.Errorf("tencent sms adapter not implemented; configure aliyun instead")
}
