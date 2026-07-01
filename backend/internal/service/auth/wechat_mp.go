package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jinang/mvp-backend/internal/config"
)

// wechatMPClient implements WeChatMPClient against the jscode2session endpoint.
type wechatMPClient struct {
	cfg    config.WechatConfig
	client *http.Client
}

// NewWeChatMPClient returns a WeChat mini-program client.
func NewWeChatMPClient(cfg config.WechatConfig) WeChatMPClient {
	return &wechatMPClient{
		cfg:    cfg,
		client: &http.Client{Timeout: 8 * time.Second},
	}
}

func (w *wechatMPClient) Code2Session(ctx context.Context, code string) (string, string, string, error) {
	if w.cfg.MPAppID == "" || w.cfg.MPAppSecret == "" {
		return "", "", "", bizError(CodeWxConfigMissing, "微信小程序未配置")
	}
	url := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		w.cfg.MPAppID, w.cfg.MPAppSecret, code,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", "", "", err
	}
	resp, err := w.client.Do(req)
	if err != nil {
		return "", "", "", err
	}
	defer resp.Body.Close()
	var out struct {
		OpenID     string `json:"openid"`
		SessionKey string `json:"session_key"`
		UnionID    string `json:"unionid"`
		ErrCode    int    `json:"errcode"`
		ErrMsg     string `json:"errmsg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", "", err
	}
	if out.ErrCode != 0 {
		return "", "", "", bizError(CodeWxCodeInvalid, fmt.Sprintf("微信登录失败: %d %s", out.ErrCode, out.ErrMsg))
	}
	return out.OpenID, out.SessionKey, out.UnionID, nil
}
