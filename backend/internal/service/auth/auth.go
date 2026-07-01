package auth

import "context"

// Profile is the user-facing account snapshot returned by auth endpoints.
type Profile struct {
	ID         uint   `json:"id"`
	Phone      string `json:"phone"`
	WxOpenID   string `json:"wx_open_id,omitempty"`
	WxUnionID  string `json:"wx_union_id,omitempty"`
	Nickname   string `json:"nickname"`
	Avatar     string `json:"avatar"`
	Status     uint8  `json:"status"`
	FreeQuota  int    `json:"free_quota"`
	InviteCode string `json:"invite_code"`
	InvitedBy  string `json:"invited_by,omitempty"`
	PhoneBound bool   `json:"phone_bound"`
	WxBound    bool   `json:"wx_bound"`
}

// AuthResult is the response of any login flow.
type AuthResult struct {
	Token   string  `json:"token"`
	Profile Profile `json:"profile"`
}

// WeChatMPClient exchanges a mini-program code for OpenID via jscode2session.
type WeChatMPClient interface {
	Code2Session(ctx context.Context, code string) (openid, sessionKey, unionid string, err error)
}

// WeChatH5Client drives the WeChat Open Platform scan-login flow for H5.
type WeChatH5Client interface {
	// QrCode returns a ticket and the URL the browser should open/scan.
	QrCode(ctx context.Context) (ticket, url string, err error)
	// Callback exchanges the OAuth code for OpenID/UnionID.
	Callback(ctx context.Context, code string) (openid, unionid string, err error)
}

// SMSProvider sends a verification code through a carrier (Aliyun/Tencent).
// Implementations must be safe for concurrent use.
type SMSProvider interface {
	Send(ctx context.Context, phone, code string) error
}

// SMSCodeService owns code generation, storage, and rate limiting.
type SMSCodeService interface {
	Send(ctx context.Context, phone, ip string) error
	Verify(ctx context.Context, phone, code string) error
}

// JWTService signs and parses application JWTs.
type JWTService interface {
	Sign(uid uint, phone, wxOpenID string) (token, jti string, err error)
	Parse(token string) (*Claims, error)
}

// Claims is the JWT payload.
type Claims struct {
	UID      uint   `json:"uid"`
	Phone    string `json:"phone"`
	WxOpenID string `json:"wx_open_id"`
	JTI      string `json:"jti"`
}

// AuthService orchestrates find-or-create user, bind, and merge across login paths.
type AuthService interface {
	// LoginByWeChatMP find-or-creates a user by OpenID and issues a JWT.
	LoginByWeChatMP(ctx context.Context, code string) (*AuthResult, error)
	// LoginByWeChatH5 find-or-creates a user by OpenID from the OAuth callback.
	LoginByWeChatH5(ctx context.Context, code string) (*AuthResult, error)
	// StartWeChatH5QrCode returns the scan URL/ticket.
	StartWeChatH5QrCode(ctx context.Context) (ticket, url string, err error)
	// SendSms sends a verification code subject to rate limits.
	SendSms(ctx context.Context, phone, ip string) error
	// LoginBySms verifies the code and find-or-creates a user by phone.
	LoginBySms(ctx context.Context, phone, code, inviteCode string) (*AuthResult, error)
	// LoginByPassword verifies phone+password (H5 optional).
	LoginByPassword(ctx context.Context, phone, password string) (*AuthResult, error)
	// BindPhone binds a phone (with verified code) to the current user, merging accounts.
	BindPhone(ctx context.Context, uid uint, phone, code string) (*Profile, error)
	// BindWeChat binds a WeChat identity (from OAuth code) to the current user, merging accounts.
	BindWeChat(ctx context.Context, uid uint, code string) (*Profile, error)
	// Logout blacklists the token's jti until expiry.
	Logout(ctx context.Context, token string) error
	// IsRevoked reports whether a jti has been blacklisted. Used by the JWT middleware.
	IsRevoked(ctx context.Context, jti string) bool
	// Me returns the current user's profile.
	Me(ctx context.Context, uid uint) (*Profile, error)
}
