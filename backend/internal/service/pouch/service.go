package pouch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jinang/mvp-backend/internal/model"
)

// Valid pouch statuses and kinds.
const (
	StatusPending  = "pending"
	StatusOpened   = "opened"
	StatusArchived = "archived"

	KindDaily   = "daily"
	KindNode    = "node"
	KindSpecial = "special"

	RarityNormal  = "normal"
	RarityRare    = "rare"
	RarityLimited = "limited"
)

var (
	ErrNotFound       = errors.New("pouch not found")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrAlreadyOpened  = errors.New("pouch already opened")
	ErrShareTokenInvalid = errors.New("invalid share token")
	ErrNotOpened      = errors.New("pouch not opened yet")
)

// Content is the structured JSON content of a pouch.
type Content struct {
	Core []string `json:"core"`
	Tips []string `json:"tips"`
	Egg  *Egg     `json:"egg,omitempty"`
}

// Egg is the easter egg content.
type Egg struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

// Service provides pouch operations.
type Service struct {
	db  *gorm.DB
	rdb *redis.Client
}

// NewService creates a new pouch service.
func NewService(db *gorm.DB, rdb *redis.Client) *Service {
	return &Service{db: db, rdb: rdb}
}

// Get returns a pouch by ID for a user (used by unboxing page).
func (s *Service) Get(ctx context.Context, uid, id uint) (*model.Pouch, error) {
	var p model.Pouch
	if err := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, uid).
		First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

// GetDaily returns the user's daily pouch for today (pending or opened).
func (s *Service) GetDaily(ctx context.Context, uid uint, today string) (*model.Pouch, error) {
	var p model.Pouch
	err := s.db.WithContext(ctx).
		Where("user_id = ? AND kind = ? AND for_date = ?", uid, KindDaily, today).
		Order("created_at DESC").
		First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

// Open opens a pending pouch.
func (s *Service) Open(ctx context.Context, uid, id uint) (*model.Pouch, error) {
	var p model.Pouch
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ? AND user_id = ?", id, uid).
			First(&p).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if p.Status != StatusPending {
			return ErrAlreadyOpened
		}
		now := time.Now()
		p.Status = StatusOpened
		p.OpenedAt = &now
		return tx.Save(&p).Error
	})
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// Reopen allows viewing an already opened pouch with valid share token.
func (s *Service) Reopen(ctx context.Context, uid, id uint, shareToken string) (*model.Pouch, error) {
	var p model.Pouch
	if err := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ? AND status = ? AND share_token = ?", id, uid, StatusOpened, shareToken).
		First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrShareTokenInvalid
		}
		return nil, err
	}
	return &p, nil
}

// GenerateShareToken creates a share token for an opened pouch.
// Requires verifying the user has shared (checked via share-referral callback).
func (s *Service) GenerateShareToken(ctx context.Context, uid, id uint, today string) (string, error) {
	var p model.Pouch
	if err := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ? AND status = ?", id, uid, StatusOpened).
		First(&p).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrNotOpened
		}
		return "", err
	}

	// Generate token
	token := fmt.Sprintf("st_%d_%d_%d", uid, id, time.Now().Unix())

	// Save to DB
	p.ShareToken = token
	if err := s.db.WithContext(ctx).Save(&p).Error; err != nil {
		return "", err
	}

	// Also cache in Redis with TTL to end of day
	if s.rdb != nil {
		ttl := endOfDayTTL(today)
		key := shareTokenKey(token)
		s.rdb.Set(ctx, key, fmt.Sprintf("%d:%d", uid, id), ttl)
	}

	return token, nil
}

// VerifyShare checks if a share token is valid in Redis (fast path).
func (s *Service) VerifyShare(ctx context.Context, token string) (uid, id uint, ok bool) {
	if s.rdb == nil {
		return 0, 0, false
	}
	val, err := s.rdb.Get(ctx, shareTokenKey(token)).Result()
	if err != nil {
		return 0, 0, false
	}
	// Parse "uid:id"
	var u, i uint
	_, err = fmt.Sscanf(val, "%d:%d", &u, &i)
	return u, i, err == nil
}

// ArchiveOldDailies archives yesterday's daily pouches.
func (s *Service) ArchiveOldDailies(ctx context.Context, beforeDate string) error {
	return s.db.WithContext(ctx).
		Model(&model.Pouch{}).
		Where("kind = ? AND for_date < ? AND status != ?", KindDaily, beforeDate, StatusArchived).
		Update("status", StatusArchived).Error
}

// ParseContent parses the JSON content string.
func ParseContent(s string) (*Content, error) {
	var c Content
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func endOfDayTTL(today string) time.Duration {
	t, _ := time.Parse("2006-01-02", today)
	end := t.AddDate(0, 0, 1).Add(-time.Second)
	return time.Until(end)
}

func shareTokenKey(token string) string {
	return fmt.Sprintf("pouch:share:%s", token)
}
