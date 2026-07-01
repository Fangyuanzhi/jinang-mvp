package model

import (
	"time"
)

// BaseModel is the shared primary key + timestamps.
type BaseModel struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// User is the unified account entity (WeChat OpenID + phone).
type User struct {
	BaseModel
	Phone      *string `gorm:"uniqueIndex;size:20" json:"phone"`
	WxOpenID   string `gorm:"index;size:64" json:"wx_open_id"`
	WxUnionID  string `gorm:"index;size:64" json:"wx_union_id"`
	Nickname   string `gorm:"size:64" json:"nickname"`
	Avatar     string `gorm:"size:512" json:"avatar"`
	Password   string `gorm:"size:128" json:"-"` // bcrypt hash, H5 only
	Status     uint8  `gorm:"default:1" json:"status"`
	FreeQuota  int    `gorm:"default:3" json:"free_quota"` // special pouch
	InviteCode string `gorm:"uniqueIndex;size:16" json:"invite_code"`
	InvitedBy  string `gorm:"index;size:16" json:"invited_by"`
}

// Contact is a manually entered person.
type Contact struct {
	BaseModel
	UserID        uint   `gorm:"uniqueIndex:uniq_user_name_birthday;size:64" json:"user_id"`
	Name          string `gorm:"size:32;uniqueIndex:uniq_user_name_birthday" json:"name"`
	Relation      string `gorm:"size:16" json:"relation"`
	BirthdayType  string `gorm:"size:8" json:"birthday_type"`                       // solar | lunar
	Birthday      string `gorm:"size:16;uniqueIndex:uniq_user_name_birthday" json:"birthday"` // YYYY-MM-DD (solar)
	Anniversary   string `gorm:"size:16" json:"anniversary"`
	Tags          string `gorm:"size:256" json:"tags"` // csv
	BudgetMin     int    `json:"budget_min"`
	BudgetMax     int    `json:"budget_max"`
	NotifyEnabled bool   `gorm:"default:true" json:"notify_enabled"`
}

// CalendarNode is a system or user node on the calendar.
type CalendarNode struct {
	BaseModel
	UserID   uint   `gorm:"index:idx_node_user_type;index:idx_node_date" json:"user_id"`      // 0 for system node
	Type     string `gorm:"size:16;index:idx_node_user_type;index:idx_node_type_date" json:"type"` // holiday | solar_term | finance | birthday | anniversary | exam | business | travel | custom
	Title    string `gorm:"size:64" json:"title"`
	NodeDate string `gorm:"size:16;index:idx_node_date;index:idx_node_type_date" json:"node_date"` // YYYY-MM-DD
	Lunar    bool   `json:"lunar"`
	LeadDays int    `json:"lead_days"` // remind N days ahead
}

// Pouch is a generated "锦囊".
type Pouch struct {
	BaseModel
	UserID    uint       `gorm:"index" json:"user_id"`
	Kind      string     `gorm:"size:16;index" json:"kind"` // daily | node | special
	Rarity    string     `gorm:"size:16" json:"rarity"`     // normal | rare | limited
	SourceID  string     `gorm:"size:64" json:"source_id"`  // template id or node id
	Title     string     `gorm:"size:128" json:"title"`
	Content   string     `gorm:"type:longtext" json:"content"` // structured JSON string
	Status    string     `gorm:"size:16;index" json:"status"`  // pending | opened | archived
	OpenedAt  *time.Time `json:"opened_at"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// ShareLog records share / invite events for analytics & reward.
type ShareLog struct {
	BaseModel
	UserID    uint   `gorm:"index" json:"user_id"`
	Kind      string `gorm:"size:16" json:"kind"`    // pouch | invite | poster
	Channel   string `gorm:"size:16" json:"channel"` // mp | h5
	TargetID  string `gorm:"size:64" json:"target_id"`
	InviteeID string `gorm:"size:64" json:"invitee_id"`
}
