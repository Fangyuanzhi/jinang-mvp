package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/jinang/mvp-backend/internal/config"
)

// aliyunSMSProvider sends codes via Aliyun SMS Common API (RPC style, HMAC-SHA1).
type aliyunSMSProvider struct {
	accessKeyID     string
	accessKeySecret string
	signName        string
	templateCode    string
	client          *http.Client
}

func newAliyunSMSProvider(cfg config.SMSConfig) *aliyunSMSProvider {
	return &aliyunSMSProvider{
		accessKeyID:     cfg.AccessKeyID,
		accessKeySecret: cfg.AccessKeySecret,
		signName:        cfg.SignName,
		templateCode:    cfg.TemplateCode,
		client:          &http.Client{Timeout: 8 * time.Second},
	}
}

func (a *aliyunSMSProvider) Send(ctx context.Context, phone, code string) error {
	if a.accessKeyID == "" || a.accessKeySecret == "" || a.signName == "" || a.templateCode == "" {
		// Credentials not provisioned: dev fallback so the flow is still testable.
		log.Printf("[SMS/aliyun-dev] phone=%s code=%s (credentials missing)", phone, code)
		return nil
	}
	params := map[string]string{
		"PhoneNumbers":  phone,
		"SignName":      a.signName,
		"TemplateCode":  a.templateCode,
		"TemplateParam": fmt.Sprintf(`{"code":"%s"}`, code),
		"Action":        "SendSms",
		"Version":       "2017-05-25",
		"Format":        "JSON",
		"RegionId":      "cn-hangzhou",
		"AccessKeyId":   a.accessKeyID,
		"SignatureMethod":   "HMAC-SHA1",
		"SignatureVersion":  "1.0",
		"SignatureNonce":    fmt.Sprintf("%d", time.Now().UnixNano()),
		"Timestamp":         time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	}
	params["Signature"] = a.sign(params)
	v := url.Values{}
	for k, val := range params {
		v.Set(k, val)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://dysmsapi.aliyuncs.com/", strings.NewReader(v.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var out struct {
		Code    string `json:"Code"`
		Message string `json:"Message"`
	}
	_ = json.Unmarshal(body, &out)
	if out.Code != "" && out.Code != "OK" {
		return fmt.Errorf("aliyun sms: %s %s", out.Code, out.Message)
	}
	return nil
}

// sign computes the Aliyun RPC signature: HMAC-SHA1 over
// "GET&%2F&<url-encoded sorted query>" using secret + "&" as key.
func (a *aliyunSMSProvider) sign(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		if k == "Signature" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(percentEncode(k))
		b.WriteByte('=')
		b.WriteString(percentEncode(params[k]))
	}
	base := "GET&" + percentEncode("/") + "&" + percentEncode(b.String())
	mac := hmac.New(sha1.New, []byte(a.accessKeySecret+"&"))
	mac.Write([]byte(base))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func percentEncode(s string) string {
	s = url.QueryEscape(s)
	s = strings.ReplaceAll(s, "+", "%20")
	s = strings.ReplaceAll(s, "*", "%2A")
	s = strings.ReplaceAll(s, "%7E", "~")
	return s
}
