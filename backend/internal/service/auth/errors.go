package auth

import "fmt"

// BizError carries a business code + message through the service layer.
// Handlers map it to the response envelope (Fail / FailHTTP).
type BizError struct {
	Code int
	Msg  string
}

func (e *BizError) Error() string { return fmt.Sprintf("code=%d msg=%s", e.Code, e.Msg) }

// bizError is the canonical constructor (kept lowercase; handlers use the codes).
func bizError(code int, msg string) *BizError { return &BizError{Code: code, Msg: msg} }

// IsBizError unwraps a BizError from an error chain; ok=false if not present.
func IsBizError(err error) (b *BizError, ok bool) {
	if err == nil {
		return nil, false
	}
	if be, ok2 := err.(*BizError); ok2 {
		return be, true
	}
	return nil, false
}

// Business error codes for the account domain.
// HTTP status is 200 for business errors (per response envelope),
// except 401 (auth) and 429 (rate limit) which use FailHTTP.
const (
	CodeOK            = 0
	CodeInvalidInput  = 4001
	CodeUnauthorized  = 4010
	CodeTokenExpired  = 4011
	CodeTokenRevoked  = 4012
	CodeUserNotFound  = 4040
	CodePhoneBound    = 4091 // phone already bound to another account
	CodeWxBound       = 4092 // wechat already bound to another account
	CodeSmsTooFrequent = 4291
	CodeSmsIpQuota    = 4292
	CodeSmsCodeWrong  = 4301
	CodeSmsCodeExpired = 4302
	CodeWxCodeInvalid = 4401
	CodeWxConfigMissing = 4402
	CodeSmsConfigMissing = 4403
	CodeInternal      = 5000
)
