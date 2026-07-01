package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/jinang/mvp-backend/internal/config"
)

// jwtService signs/parses HS256 JWTs with uid/phone/wx_open_id/jti claims.
type jwtService struct {
	secret []byte
	ttl    time.Duration
}

// NewJWTService builds a JWTService from app config.
func NewJWTService(cfg config.AppConfig) JWTService {
	ttl := time.Duration(cfg.JWTTTLHours) * time.Hour
	if ttl <= 0 {
		ttl = 168 * time.Hour // default 7d
	}
	return &jwtService{secret: []byte(cfg.JWTSecret), ttl: ttl}
}

type jwtClaims struct {
	UID      uint   `json:"uid"`
	Phone    string `json:"phone"`
	WxOpenID string `json:"wx_open_id"`
	JTI      string `json:"jti"`
	jwt.RegisteredClaims
}

func (j *jwtService) Sign(uid uint, phone, wxOpenID string) (string, string, error) {
	jti := uuid.NewString()
	now := time.Now()
	c := jwtClaims{
		UID:      uid,
		Phone:    phone,
		WxOpenID: wxOpenID,
		JTI:      jti,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.ttl)),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	s, err := tok.SignedString(j.secret)
	if err != nil {
		return "", "", fmt.Errorf("sign jwt: %w", err)
	}
	return s, jti, nil
}

func (j *jwtService) Parse(token string) (*Claims, error) {
	var c jwtClaims
	_, err := jwt.ParseWithClaims(token, &c, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return j.secret, nil
	})
	if err != nil {
		return nil, bizError(CodeTokenExpired, "token 无效或已过期")
	}
	return &Claims{UID: c.UID, Phone: c.Phone, WxOpenID: c.WxOpenID, JTI: c.JTI}, nil
}
