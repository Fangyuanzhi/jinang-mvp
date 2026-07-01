package contact

import (
	"strconv"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/event"
	"github.com/jinang/mvp-backend/internal/model"
)

// RegisterPouchOnContactCreated subscribes to contact.created and creates a
// pending birthday Pouch for the next occurrence of the contact's birthday.
// This satisfies the contact spec's "录入后价值反馈" requirement; the full
// pouch content/rarity is filled in by the special-pouch change.
func RegisterPouchOnContactCreated(bus *event.Bus, db *gorm.DB, log *zap.Logger) {
	if bus == nil {
		return
	}
	bus.Subscribe(TopicCreated, func(e event.Event) {
		c, ok := e.Payload.(*model.Contact)
		if !ok || c == nil || c.Birthday == "" {
			return
		}
		next, err := NextBirthday(c.Birthday, time.Now())
		if err != nil {
			log.Warn("contact.created: next birthday", zap.Error(err))
			return
		}
		t, _ := time.ParseInLocation("2006-01-02", next, time.Local)
		p := model.Pouch{
			UserID:    c.UserID,
			Kind:      "node",
			Rarity:    "normal",
			SourceID:  strconv.FormatUint(uint64(c.ID), 10),
			Title:     c.Name + "的生日锦囊",
			Status:    "pending",
			ExpiresAt: &t,
		}
		if err := db.Create(&p).Error; err != nil {
			log.Warn("contact.created: create pending pouch", zap.Error(err))
		}
	})
}
