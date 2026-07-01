package contact

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/event"
	"github.com/jinang/mvp-backend/internal/model"
)

const (
	TopicCreated = "contact.created"
)

// ContactInput is the writable shape for create/update/import.
type ContactInput struct {
	Name          string `json:"name"`
	Relation      string `json:"relation"`
	BirthdayType  string `json:"birthday_type"`
	Birthday      string `json:"birthday"`
	Anniversary   string `json:"anniversary"`
	Tags          string `json:"tags"`
	BudgetMin     int    `json:"budget_min"`
	BudgetMax     int    `json:"budget_max"`
	NotifyEnabled *bool  `json:"notify_enabled"` // pointer so "omit" ≠ false
}

// Service is the contact management surface.
type Service struct {
	db  *gorm.DB
	bus *event.Bus
}

// New builds a contact Service. bus may be nil (events are then no-ops).
func New(db *gorm.DB, bus *event.Bus) *Service {
	return &Service{db: db, bus: bus}
}

// List returns the user's contacts ordered by name.
func (s *Service) List(ctx context.Context, uid uint) ([]model.Contact, error) {
	var cs []model.Contact
	err := s.db.WithContext(ctx).Where("user_id = ?", uid).Order("name ASC").Find(&cs).Error
	return cs, err
}

// Get returns one contact, scoped to the user.
func (s *Service) Get(ctx context.Context, uid, id uint) (*model.Contact, error) {
	var c model.Contact
	if err := s.db.WithContext(ctx).Where("user_id = ? AND id = ?", uid, id).First(&c).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &c, nil
}

// Create inserts a contact. Birthday is normalized to solar per BirthdayType.
// Returns the created contact and a hint describing the unlocked pouch.
func (s *Service) Create(ctx context.Context, uid uint, in ContactInput) (*model.Contact, string, error) {
	if in.Name == "" {
		return nil, "", ErrNameRequired
	}
	birthday, err := NormalizeBirthday(in.BirthdayType, in.Birthday)
	if err != nil {
		return nil, "", err
	}
	notify := true
	if in.NotifyEnabled != nil {
		notify = *in.NotifyEnabled
	}
	c := model.Contact{
		UserID:        uid,
		Name:          in.Name,
		Relation:      in.Relation,
		BirthdayType:  in.BirthdayType,
		Birthday:      birthday,
		Anniversary:   in.Anniversary,
		Tags:          in.Tags,
		BudgetMin:     in.BudgetMin,
		BudgetMax:     in.BudgetMax,
		NotifyEnabled: notify,
	}
	if err := s.db.WithContext(ctx).Create(&c).Error; err != nil {
		return nil, "", err
	}
	hint := s.emitCreated(ctx, &c)
	return &c, hint, nil
}

// Update mutates an existing contact. Only non-empty / non-nil fields are written
// so partial updates don't clobber the record.
func (s *Service) Update(ctx context.Context, uid, id uint, in ContactInput) (*model.Contact, error) {
	c, err := s.Get(ctx, uid, id)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{}
	if in.Name != "" {
		updates["name"] = in.Name
	}
	if in.Relation != "" {
		updates["relation"] = in.Relation
	}
	if in.BirthdayType != "" {
		updates["birthday_type"] = in.BirthdayType
	}
	if in.Birthday != "" {
		birthday, err := NormalizeBirthday(in.BirthdayType, in.Birthday)
		if err != nil {
			return nil, err
		}
		updates["birthday"] = birthday
	}
	if in.Anniversary != "" {
		updates["anniversary"] = in.Anniversary
	}
	if in.Tags != "" {
		updates["tags"] = in.Tags
	}
	if in.BudgetMin != 0 {
		updates["budget_min"] = in.BudgetMin
	}
	if in.BudgetMax != 0 {
		updates["budget_max"] = in.BudgetMax
	}
	if in.NotifyEnabled != nil {
		updates["notify_enabled"] = *in.NotifyEnabled
	}
	if len(updates) == 0 {
		return c, nil
	}
	if err := s.db.WithContext(ctx).Model(c).Updates(updates).Error; err != nil {
		return nil, err
	}
	return s.Get(ctx, uid, id)
}

// Delete removes a contact (hard delete; dedupe index stays consistent).
func (s *Service) Delete(ctx context.Context, uid, id uint) error {
	res := s.db.WithContext(ctx).Where("user_id = ? AND id = ?", uid, id).Delete(&model.Contact{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// SetNotify toggles the remind switch.
func (s *Service) SetNotify(ctx context.Context, uid, id uint, enabled bool) error {
	res := s.db.WithContext(ctx).Model(&model.Contact{}).
		Where("user_id = ? AND id = ?", uid, id).
		Update("notify_enabled", enabled)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Import upserts a batch: for each item, find by (user_id, name, birthday);
// if found, update non-empty fields; else create. Returns counts.
func (s *Service) Import(ctx context.Context, uid uint, items []ContactInput) (created, updated int, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, in := range items {
			if in.Name == "" {
				continue
			}
			birthday, nerr := NormalizeBirthday(in.BirthdayType, in.Birthday)
			if nerr != nil {
				return nerr
			}
			var existing model.Contact
			findErr := tx.Where("user_id = ? AND name = ? AND birthday = ?", uid, in.Name, birthday).First(&existing).Error
			if findErr == nil {
				ups := map[string]any{}
				if in.Relation != "" && existing.Relation == "" {
					ups["relation"] = in.Relation
				}
				if in.Anniversary != "" && existing.Anniversary == "" {
					ups["anniversary"] = in.Anniversary
				}
				if in.Tags != "" && existing.Tags == "" {
					ups["tags"] = in.Tags
				}
				if in.BudgetMin != 0 && existing.BudgetMin == 0 {
					ups["budget_min"] = in.BudgetMin
				}
				if in.BudgetMax != 0 && existing.BudgetMax == 0 {
					ups["budget_max"] = in.BudgetMax
				}
				if len(ups) > 0 {
					if err := tx.Model(&existing).Updates(ups).Error; err != nil {
						return err
					}
				}
				updated++
				continue
			}
			if !errors.Is(findErr, gorm.ErrRecordNotFound) {
				return findErr
			}
			notify := true
			if in.NotifyEnabled != nil {
				notify = *in.NotifyEnabled
			}
			c := model.Contact{
				UserID:        uid,
				Name:          in.Name,
				Relation:      in.Relation,
				BirthdayType:  in.BirthdayType,
				Birthday:      birthday,
				Anniversary:   in.Anniversary,
				Tags:          in.Tags,
				BudgetMin:     in.BudgetMin,
				BudgetMax:     in.BudgetMax,
				NotifyEnabled: notify,
			}
			if err := tx.Create(&c).Error; err != nil {
				return err
			}
			// Emit per created contact (inside tx the row is visible; emit after commit).
			s.emitCreated(ctx, &c)
			created++
		}
		return nil
	})
	return
}

// emitCreated publishes the contact.created event. Returns a user-facing hint.
func (s *Service) emitCreated(ctx context.Context, c *model.Contact) string {
	if s.bus != nil {
		s.bus.Publish(event.Event{Topic: TopicCreated, Payload: c})
	}
	if c.Birthday != "" {
		return fmt.Sprintf("已为 %s 解锁生日专属锦囊，到时间会提醒你拆", c.Name)
	}
	return fmt.Sprintf("已保存联系人 %s", c.Name)
}

// NextBirthday returns the next annual occurrence of birthday from "now", as a
// civil date string. Exported for the pouch subscriber.
func NextBirthday(birthday string, now time.Time) (string, error) {
	_, m, d, ok := parseDate(birthday)
	if !ok {
		return "", fmt.Errorf("invalid birthday: %s", birthday)
	}
	year := now.Year()
	// Try this year's occurrence; if past, use next year.
	cand := time.Date(year, time.Month(m), d, 0, 0, 0, 0, now.Location())
	if cand.Before(now) {
		cand = time.Date(year+1, time.Month(m), d, 0, 0, 0, 0, now.Location())
	}
	return cand.Format("2006-01-02"), nil
}

var (
	ErrNotFound      = errors.New("contact not found")
	ErrNameRequired  = errors.New("name is required")
)
