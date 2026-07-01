package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/config"
	"github.com/jinang/mvp-backend/internal/model"
)

const (
	keyJwtBlacklist = "jwt:blk:%s" // jti -> 1, TTL = remaining token ttl
	inviteCodeLen   = 8
)

// service is the concrete AuthService.
type service struct {
	db      *gorm.DB
	rdb     *redis.Client
	jwt     JWTService
	wxMP    WeChatMPClient
	wxH5    WeChatH5Client
	smsCode SMSCodeService
	cfg     *config.Config
	log     *zap.Logger
}

// New builds an AuthService from its sub-components.
func New(
	db *gorm.DB,
	rdb *redis.Client,
	jwt JWTService,
	wxMP WeChatMPClient,
	wxH5 WeChatH5Client,
	smsCode SMSCodeService,
	cfg *config.Config,
	log *zap.Logger,
) AuthService {
	return &service{db: db, rdb: rdb, jwt: jwt, wxMP: wxMP, wxH5: wxH5, smsCode: smsCode, cfg: cfg, log: log}
}

// ---- WeChat ----

func (s *service) LoginByWeChatMP(ctx context.Context, code string) (*AuthResult, error) {
	openid, _, unionid, err := s.wxMP.Code2Session(ctx, code)
	if err != nil {
		return nil, err
	}
	u, err := s.findOrCreateByOpenID(openid, unionid)
	if err != nil {
		return nil, err
	}
	return s.issue(u)
}

func (s *service) LoginByWeChatH5(ctx context.Context, code string) (*AuthResult, error) {
	openid, unionid, err := s.wxH5.Callback(ctx, code)
	if err != nil {
		return nil, err
	}
	u, err := s.findOrCreateByOpenID(openid, unionid)
	if err != nil {
		return nil, err
	}
	return s.issue(u)
}

func (s *service) StartWeChatH5QrCode(ctx context.Context) (string, string, error) {
	return s.wxH5.QrCode(ctx)
}

// ---- SMS / password ----

func (s *service) SendSms(ctx context.Context, phone, ip string) error {
	return s.smsCode.Send(ctx, phone, ip)
}

func (s *service) LoginBySms(ctx context.Context, phone, code, inviteCode string) (*AuthResult, error) {
	if err := s.smsCode.Verify(ctx, phone, code); err != nil {
		return nil, err
	}
	u, err := s.findOrCreateByPhone(phone, inviteCode)
	if err != nil {
		return nil, err
	}
	return s.issue(u)
}

func (s *service) LoginByPassword(ctx context.Context, phone, password string) (*AuthResult, error) {
	var u model.User
	if err := s.db.WithContext(ctx).Where("phone = ?", phone).First(&u).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, bizError(CodeUserNotFound, "用户不存在")
		}
		return nil, err
	}
	if u.Password == "" {
		return nil, bizError(CodeUnauthorized, "未设置密码，请使用验证码登录")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return nil, bizError(CodeUnauthorized, "手机号或密码错误")
	}
	return s.issue(&u)
}

// ---- Bind / merge ----

func (s *service) BindPhone(ctx context.Context, uid uint, phone, code string) (*Profile, error) {
	if err := s.smsCode.Verify(ctx, phone, code); err != nil {
		return nil, err
	}
	var cur model.User
	if err := s.db.WithContext(ctx).First(&cur, uid).Error; err != nil {
		return nil, err
	}
	if cur.Phone != nil && *cur.Phone == phone {
		return s.toProfile(&cur), nil
	}
	// Merge: if another account already owns this phone, re-parent its data to cur
	// and deactivate it. Latest (cur) wins; conflicts get logged for review.
	var other model.User
	err := s.db.WithContext(ctx).Where("phone = ? AND id <> ?", phone, uid).First(&other).Error
	if err == nil {
		otherPhone := ""
		if other.Phone != nil {
			otherPhone = *other.Phone
		}
		if err := s.reparentAndDeactivate(ctx, &cur, &other, otherPhone, ""); err != nil {
			return nil, err
		}
		s.log.Warn("phone bind merged accounts",
			zap.Uint("keep", cur.ID), zap.Uint("merged", other.ID), zap.String("phone", phone))
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	cur.Phone = &phone
	if err := s.db.WithContext(ctx).Model(&cur).Update("phone", phone).Error; err != nil {
		return nil, err
	}
	return s.toProfile(&cur), nil
}

func (s *service) BindWeChat(ctx context.Context, uid uint, code string) (*Profile, error) {
	openid, unionid, err := s.wxH5.Callback(ctx, code)
	if err != nil {
		return nil, err
	}
	var cur model.User
	if err := s.db.WithContext(ctx).First(&cur, uid).Error; err != nil {
		return nil, err
	}
	if cur.WxOpenID == openid {
		return s.toProfile(&cur), nil
	}
	var other model.User
	err = s.db.WithContext(ctx).Where("wx_open_id = ? AND id <> ?", openid, uid).First(&other).Error
	if err == nil {
		otherPhone := ""
		if other.Phone != nil {
			otherPhone = *other.Phone
		}
		if err := s.reparentAndDeactivate(ctx, &cur, &other, otherPhone, unionid); err != nil {
			return nil, err
		}
		s.log.Warn("wechat bind merged accounts",
			zap.Uint("keep", cur.ID), zap.Uint("merged", other.ID), zap.String("openid", openid))
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	cur.WxOpenID = openid
	cur.WxUnionID = unionid
	if err := s.db.WithContext(ctx).Model(&cur).Updates(map[string]any{
		"wx_open_id":  openid,
		"wx_union_id": unionid,
	}).Error; err != nil {
		return nil, err
	}
	return s.toProfile(&cur), nil
}

// ---- Session ----

func (s *service) Logout(ctx context.Context, token string) error {
	c, err := s.jwt.Parse(token)
	if err != nil {
		return nil // already invalid; treat as logged out
	}
	// Blacklist jti for the remaining ttl (bounded by 7d safety cap).
	ttl := 168 * time.Hour
	_ = s.rdb.Set(ctx, fmt.Sprintf(keyJwtBlacklist, c.JTI), 1, ttl).Err()
	return nil
}

func (s *service) Me(ctx context.Context, uid uint) (*Profile, error) {
	var u model.User
	if err := s.db.WithContext(ctx).First(&u, uid).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, bizError(CodeUserNotFound, "用户不存在")
		}
		return nil, err
	}
	return s.toProfile(&u), nil
}

// IsRevoked checks the JWT blacklist. Used by the JWT middleware.
func (s *service) IsRevoked(ctx context.Context, jti string) bool {
	n, err := s.rdb.Exists(ctx, fmt.Sprintf(keyJwtBlacklist, jti)).Result()
	if err != nil {
		return false
	}
	return n > 0
}

// ---- helpers ----

func (s *service) findOrCreateByOpenID(openid, unionid string) (*model.User, error) {
	if openid == "" {
		return nil, bizError(CodeWxCodeInvalid, "openid 为空")
	}
	var u model.User
	err := s.db.Where("wx_open_id = ?", openid).First(&u).Error
	if err == nil {
		if unionid != "" && u.WxUnionID == "" {
			_ = s.db.Model(&u).Update("wx_union_id", unionid).Error
			u.WxUnionID = unionid
		}
		return &u, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	u = model.User{
		WxOpenID:   openid,
		WxUnionID:  unionid,
		Status:     1,
		FreeQuota:  s.cfg.Pouch.NewUserFreeQuota,
		InviteCode: genInviteCode(),
	}
	if err := s.db.Create(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *service) findOrCreateByPhone(phone, inviteCode string) (*model.User, error) {
	var u model.User
	err := s.db.Where("phone = ?", phone).First(&u).Error
	if err == nil {
		return &u, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	u = model.User{
		Phone:      &phone,
		Status:     1,
		FreeQuota:  s.cfg.Pouch.NewUserFreeQuota,
		InviteCode: genInviteCode(),
		InvitedBy:  inviteCode,
	}
	if err := s.db.Create(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *service) issue(u *model.User) (*AuthResult, error) {
	tok, _, err := s.jwt.Sign(u.ID, phoneStr(u), u.WxOpenID)
	if err != nil {
		return nil, err
	}
	return &AuthResult{Token: tok, Profile: *s.toProfile(u)}, nil
}

func (s *service) toProfile(u *model.User) *Profile {
	p := &Profile{
		ID:         u.ID,
		WxOpenID:   u.WxOpenID,
		WxUnionID:  u.WxUnionID,
		Nickname:   u.Nickname,
		Avatar:     u.Avatar,
		Status:     u.Status,
		FreeQuota:  u.FreeQuota,
		InviteCode: u.InviteCode,
		InvitedBy:  u.InvitedBy,
		WxBound:    u.WxOpenID != "",
	}
	if u.Phone != nil {
		p.Phone = *u.Phone
		p.PhoneBound = *u.Phone != ""
	}
	return p
}

// phoneStr safely dereferences the nullable phone for JWT claims.
func phoneStr(u *model.User) string {
	if u.Phone != nil {
		return *u.Phone
	}
	return ""
}

// reparentAndDeactivate moves other's dependent rows to cur and deactivates other.
// otherPhone/otherUnionID are carried over to cur when cur lacks them.
func (s *service) reparentAndDeactivate(ctx context.Context, cur, other *model.User, otherPhone, otherUnionID string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Contact{}).Where("user_id = ?", other.ID).Update("user_id", cur.ID).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.CalendarNode{}).Where("user_id = ?", other.ID).Update("user_id", cur.ID).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.Pouch{}).Where("user_id = ?", other.ID).Update("user_id", cur.ID).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.ShareLog{}).Where("user_id = ?", other.ID).Update("user_id", cur.ID).Error; err != nil {
			return err
		}
		// Carry over the bound identity cur is missing.
		newPhone := ""
		if cur.Phone == nil || *cur.Phone == "" {
			newPhone = otherPhone
		}
		newOpenID, newUnionID := cur.WxOpenID, cur.WxUnionID
		if cur.WxOpenID == "" && other.WxOpenID != "" {
			newOpenID = other.WxOpenID
			newUnionID = otherUnionID
		}
		// Quota stacks so the user doesn't lose the merged account's allotment.
		newQuota := cur.FreeQuota + other.FreeQuota
		// Free other's unique slots (phone / wx_open_id) and deactivate it BEFORE
		// writing cur, so the unique indexes don't collide mid-transaction.
		// phone is a nullable *string: set to NULL (not "") to avoid empty-string
		// unique collisions among all no-phone users.
		if err := tx.Model(&model.User{}).Where("id = ?", other.ID).Updates(map[string]any{
			"phone":       nil,
			"wx_open_id":  "",
			"wx_union_id": "",
			"status":      0,
		}).Error; err != nil {
			return err
		}
		updates := map[string]any{
			"wx_open_id":  newOpenID,
			"wx_union_id": newUnionID,
			"free_quota":  newQuota,
		}
		if newPhone != "" {
			updates["phone"] = newPhone
			cur.Phone = &newPhone
		}
		cur.WxOpenID = newOpenID
		cur.WxUnionID = newUnionID
		cur.FreeQuota = newQuota
		return tx.Model(cur).Updates(updates).Error
	})
}

func genInviteCode() string {
	b := make([]byte, inviteCodeLen/2+1)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("JN%d", time.Now().UnixNano()%1000000)
	}
	return hex.EncodeToString(b)[:inviteCodeLen]
}
