package share

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jinang/mvp-backend/internal/event"
	"github.com/jinang/mvp-backend/internal/model"
)

const (
	KindPouch          = "pouch"
	KindInvite         = "invite"
	KindPoster         = "poster"
	KindInviteReward   = "invite_reward"
	KindDuoPouch       = "duo_pouch"
	
	ChannelMP          = "mp"
	ChannelH5          = "h5"
	
	RewardTypeQuota    = "quota"
	RewardTypeDuoSlot  = "duo_slot"
	
	InviteRewardAmount = 2 // +2 quota each
)

var (
	ErrDuplicateReward = errors.New("reward already given")
	ErrInvalidInviteCode = errors.New("invalid invite code")
	ErrSelfInvite        = errors.New("cannot invite yourself")
	ErrInviteeNotFound   = errors.New("invitee not found or not bound phone")
	ErrInviteLimitReached = errors.New("invite limit reached for this IP/device")
	ErrInviteeAlreadyExists = errors.New("invitee already has account")
)

// Service handles share and referral logic.
type Service struct {
	db  *gorm.DB
	rdb *redis.Client
	bus *event.Bus
}

// NewService creates a share service.
func NewService(db *gorm.DB, rdb *redis.Client, bus *event.Bus) *Service {
	return &Service{db: db, rdb: rdb, bus: bus}
}

// GenerateInviteLink creates an H5 invite link.
func (s *Service) GenerateInviteLink(ctx context.Context, uid uint, inviteCode string) (string, error) {
	// Verify user has valid invite code
	var user model.User
	if err := s.db.WithContext(ctx).Where("id = ? AND invite_code = ?", uid, inviteCode).First(&user).Error; err != nil {
		return "", ErrInvalidInviteCode
	}
	
	// Build invite link
	return fmt.Sprintf("https://jinang.example.com/invite?code=%s", inviteCode), nil
}

// GeneratePoster creates a poster record (actual generation async).
func (s *Service) GeneratePoster(ctx context.Context, uid uint, pouchID uint, channel string) (*PosterResult, error) {
	// Verify pouch belongs to user
	var pouch model.Pouch
	if err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", pouchID, uid).First(&pouch).Error; err != nil {
		return nil, err
	}
	
	// Record share intent
	log := model.ShareLog{
		UserID:   uid,
		Kind:     KindPoster,
		Channel:  channel,
		TargetID: fmt.Sprintf("%d", pouchID),
	}
	if err := s.db.WithContext(ctx).Create(&log).Error; err != nil {
		return nil, err
	}
	
	// Generate OSS URL placeholder (actual image generation would be async)
	// In MVP, we return a placeholder URL that would trigger generation
	posterURL := fmt.Sprintf("https://jinang-oss.example.com/posters/%d_%d_%d.png", uid, pouchID, time.Now().Unix())
	
	return &PosterResult{
		PosterURL: posterURL,
		PouchID:   pouchID,
		Rarity:    pouch.Rarity,
	}, nil
}

// RecordShareCallback records a successful share from onShareAppMessage.
func (s *Service) RecordShareCallback(ctx context.Context, uid uint, kind, channel, targetID string) error {
	log := model.ShareLog{
		UserID:   uid,
		Kind:     kind,
		Channel:  channel,
		TargetID: targetID,
	}
	return s.db.WithContext(ctx).Create(&log).Error
}

// GetMyInvitees returns user's invite records with invitee details.
func (s *Service) GetMyInvitees(ctx context.Context, uid uint) ([]InviteeInfo, error) {
	var logs []model.ShareLog
	if err := s.db.WithContext(ctx).
		Where("user_id = ? AND kind = ?", uid, KindInvite).
		Order("created_at DESC").
		Find(&logs).Error; err != nil {
		return nil, err
	}
	
	// Get invitee details
	var result []InviteeInfo
	for _, log := range logs {
		var invitee model.User
		s.db.WithContext(ctx).Select("id", "nickname", "phone", "created_at").Where("id = ?", log.InviteeID).First(&invitee)
		
		info := InviteeInfo{
			InviteeID:   log.InviteeID,
			Rewarded:    log.Rewarded,
			InvitedAt:   log.CreatedAt,
		}
		if invitee.ID > 0 {
			info.Nickname = invitee.Nickname
			if invitee.Phone != nil && *invitee.Phone != "" {
				info.PhoneMasked = maskPhone(*invitee.Phone)
			}
		}
		result = append(result, info)
	}
	
	return result, nil
}

// ProcessInvite processes an invite code when a user registers/logs in.
// Must be called after user is created.
func (s *Service) ProcessInvite(ctx context.Context, inviteeID uint, inviteCode string, clientIP, deviceHash string) error {
	if inviteCode == "" {
		return nil
	}
	
	// Find inviter
	var inviter model.User
	if err := s.db.WithContext(ctx).Where("invite_code = ?", inviteCode).First(&inviter).Error; err != nil {
		return ErrInvalidInviteCode
	}
	
	// Check self-invite
	if inviter.ID == inviteeID {
		return ErrSelfInvite
	}
	
	// Check if invitee already exists (not first registration)
	var existingInvite model.ShareLog
	if err := s.db.WithContext(ctx).Where("invitee_id = ? AND kind = ?", inviteeID, KindInvite).First(&existingInvite).Error; err == nil {
		return ErrInviteeAlreadyExists
	}
	
	// Anti-fraud: Check IP + device limits
	if err := s.checkInviteLimits(ctx, inviter.ID, inviteeID, clientIP, deviceHash); err != nil {
		return err
	}
	
	// Record invite relationship
	inviteLog := model.ShareLog{
		UserID:     inviter.ID,
		Kind:       KindInvite,
		Channel:    ChannelMP,
		TargetID:   inviter.InviteCode,
		InviteeID:  inviteeID,
		InviteeIP:  clientIP,
		DeviceHash: deviceHash,
		Rewarded:   false,
	}
	if err := s.db.WithContext(ctx).Create(&inviteLog).Error; err != nil {
		return err
	}
	
	// Update invitee's invited_by
	if err := s.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", inviteeID).Update("invited_by", inviter.InviteCode).Error; err != nil {
		return err
	}
	
	// Emit event for async reward processing (when phone is bound)
	if s.bus != nil {
		s.bus.Publish(event.Event{
			Topic: "user.invited",
			Payload: InviteEvent{
				InviterID: inviter.ID,
				InviteeID: inviteeID,
			},
		})
	}
	
	return nil
}

// checkInviteLimits enforces anti-fraud rules.
func (s *Service) checkInviteLimits(ctx context.Context, inviterID, inviteeID uint, clientIP, deviceHash string) error {
	// Rule 1: Same device hash 24h limit (5 invites)
	if deviceHash != "" {
		key := fmt.Sprintf("invite:device:%s:%s", deviceHash, time.Now().Format("2006-01-02"))
		if s.rdb != nil {
			count, _ := s.rdb.Get(ctx, key).Int()
			if count >= 5 {
				return ErrInviteLimitReached
			}
			s.rdb.Incr(ctx, key)
			s.rdb.Expire(ctx, key, 24*time.Hour)
		}
	}
	
	// Rule 2: Same IP 24h limit (10 invites)
	if clientIP != "" {
		// Normalize IP (remove port)
		host, _, _ := net.SplitHostPort(clientIP)
		if host == "" {
			host = clientIP
		}
		key := fmt.Sprintf("invite:ip:%s:%s", host, time.Now().Format("2006-01-02"))
		if s.rdb != nil {
			count, _ := s.rdb.Get(ctx, key).Int()
			if count >= 10 {
				return ErrInviteLimitReached
			}
			s.rdb.Incr(ctx, key)
			s.rdb.Expire(ctx, key, 24*time.Hour)
		}
	}
	
	return nil
}

// GiveInviteReward gives +2 quota to both inviter and invitee.
// Should be called when invitee binds phone (first time).
func (s *Service) GiveInviteReward(ctx context.Context, inviterID, inviteeID uint) error {
	// Check if already rewarded (idempotent)
	var existing model.ShareLog
	if err := s.db.WithContext(ctx).Where("user_id = ? AND invitee_id = ? AND kind = ? AND rewarded = ?", 
		inviterID, inviteeID, KindInvite, true).First(&existing).Error; err == nil {
		return ErrDuplicateReward
	}
	
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Update inviter quota
		if err := tx.Model(&model.User{}).Where("id = ?", inviterID).
			Update("free_quota", gorm.Expr("free_quota + ?", InviteRewardAmount)).Error; err != nil {
			return err
		}
		
		// Update invitee quota
		if err := tx.Model(&model.User{}).Where("id = ?", inviteeID).
			Update("free_quota", gorm.Expr("free_quota + ?", InviteRewardAmount)).Error; err != nil {
			return err
		}
		
		// Mark as rewarded
		if err := tx.Model(&model.ShareLog{}).
			Where("user_id = ? AND invitee_id = ? AND kind = ?", inviterID, inviteeID, KindInvite).
			Updates(map[string]interface{}{
				"rewarded":    true,
				"reward_type": RewardTypeQuota,
			}).Error; err != nil {
			return err
		}
		
		// Create reward log
		rewardLog := model.ShareLog{
			UserID:     inviterID,
			Kind:       KindInviteReward,
			Channel:    "system",
			TargetID:   fmt.Sprintf("%d", inviteeID),
			InviteeID:  inviteeID,
			Rewarded:   true,
			RewardType: RewardTypeQuota,
		}
		return tx.Create(&rewardLog).Error
	})
}

// JoinDuoPouch allows user B to join a duo pouch.
func (s *Service) JoinDuoPouch(ctx context.Context, duoID, userID uint) error {
	var duo model.DuoPouch
	if err := s.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND status = ?", duoID, "pending").
		First(&duo).Error; err != nil {
		return err
	}
	
	// Check if already joined by someone else
	if duo.UserB != 0 && duo.UserB != userID {
		return errors.New("duo pouch already joined by another user")
	}
	
	// Check if user is trying to join their own
	if duo.UserA == userID {
		return errors.New("cannot join your own duo pouch")
	}
	
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(&duo).Updates(map[string]interface{}{
		"user_b":     userID,
		"status":     "joined",
		"joined_at":  &now,
	}).Error; err != nil {
		return err
	}
	
	// Grant +1 quota to both users
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.User{}).Where("id = ?", duo.UserA).
			Update("free_quota", gorm.Expr("free_quota + 1")).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.User{}).Where("id = ?", userID).
			Update("free_quota", gorm.Expr("free_quota + 1")).Error; err != nil {
			return err
		}
		return nil
	})
}

// GenerateDeviceHash creates a device fingerprint from request headers.
func GenerateDeviceHash(headers map[string]string) string {
	// Combine user-agent and other identifying info
	ua := headers["User-Agent"]
	platform := headers["platform"]
	model := headers["model"]
	
	data := fmt.Sprintf("%s|%s|%s", ua, platform, model)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])[:16]
}

func maskPhone(phone string) string {
	if len(phone) < 8 {
		return phone
	}
	return phone[:3] + "****" + phone[len(phone)-4:]
}

// Types for external use.
type PosterResult struct {
	PosterURL string `json:"poster_url"`
	PouchID   uint   `json:"pouch_id"`
	Rarity    string `json:"rarity"`
}

type InviteeInfo struct {
	InviteeID   uint      `json:"invitee_id"`
	Nickname    string    `json:"nickname"`
	PhoneMasked string    `json:"phone_masked,omitempty"`
	Rewarded    bool      `json:"rewarded"`
	InvitedAt   time.Time `json:"invited_at"`
}
type InviteEvent struct {
	InviterID uint `json:"inviter_id"`
	InviteeID uint `json:"invitee_id"`
}
