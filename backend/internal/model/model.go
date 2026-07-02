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
	Phone           *string    `gorm:"uniqueIndex;size:20" json:"phone"`
	WxOpenID        string     `gorm:"index;size:64" json:"wx_open_id"`
	WxUnionID       string     `gorm:"index;size:64" json:"wx_union_id"`
	Nickname        string     `gorm:"size:64" json:"nickname"`
	Avatar          string     `gorm:"size:512" json:"avatar"`
	Password        string     `gorm:"size:128" json:"-"` // bcrypt hash, H5 only
	Status          uint8      `gorm:"default:1;index:idx_user_status_cancel" json:"status"` // 1=active, 9=cancel_requested
	FreeQuota       int        `gorm:"default:3" json:"free_quota"` // special pouch
	InviteCode      string     `gorm:"uniqueIndex;size:16" json:"invite_code"`
	InvitedBy       string     `gorm:"index;size:16" json:"invited_by"`
	PrivacyAgreedAt *time.Time `json:"privacy_agreed_at,omitempty"`
	CancelRequestedAt *time.Time `json:"cancel_requested_at,omitempty"`
}

// UserPreferences stores user settings and preferences.
type UserPreferences struct {
	BaseModel
	UserID        uint   `gorm:"uniqueIndex" json:"user_id"`
	NotifyDaily   bool   `gorm:"default:true" json:"notify_daily"`      // daily pouch notification
	NotifyNode    bool   `gorm:"default:true" json:"notify_node"`       // node reminder notification
	NotifyEmail   bool   `gorm:"default:false" json:"notify_email"`     // email notification (if provided)
	Theme         string `gorm:"size:16;default:'light'" json:"theme"` // light | dark (placeholder)
	Language      string `gorm:"size:8;default:'zh'" json:"language"`   // zh | en (placeholder)
	PrivacyLevel  string `gorm:"size:16;default:'normal'" json:"privacy_level"` // normal | strict
}

// ExportJob tracks async data export tasks.
type ExportJob struct {
	BaseModel
	UserID     uint       `gorm:"index" json:"user_id"`
	Status     string     `gorm:"size:16;index" json:"status"` // pending | processing | completed | failed
	Format     string     `gorm:"size:8" json:"format"`        // json | csv
	OSSURL     string     `gorm:"size:512" json:"oss_url,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	ErrorMsg   string     `gorm:"size:256" json:"error_msg,omitempty"`
	FileSize   int64      `json:"file_size,omitempty"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
}

// PouchFavorite records user favorite pouches.
type PouchFavorite struct {
	BaseModel
	UserID   uint `gorm:"uniqueIndex:idx_fav_user_pouch" json:"user_id"`
	PouchID  uint `gorm:"uniqueIndex:idx_fav_user_pouch" json:"pouch_id"`
}

// QuotaHistory records quota changes for audit.
type QuotaHistory struct {
	BaseModel
	UserID   uint   `gorm:"index" json:"user_id"`
	Change   int    `json:"change"`                    // +N or -N
	Reason   string `gorm:"size:32" json:"reason"`     // init | generate | reward | invite | ad | admin
	Detail   string `gorm:"size:128" json:"detail"`   // free text for context
	Balance  int    `json:"balance"`                   // balance after change
}

// Event stores analytics events.
type Event struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	UserID   *uint  `gorm:"index:idx_event_user_ts" json:"user_id,omitempty"`
	AnonID   string `gorm:"size:64;index:idx_event_anon" json:"anon_id,omitempty"`
	Name     string `gorm:"size:64;index" json:"name"`
	Props    string `gorm:"type:text" json:"props,omitempty"` // JSON string
	IP       string `gorm:"size:64;index" json:"ip"`
	UA       string `gorm:"size:256" json:"ua,omitempty"`
	TS       int64  `gorm:"index:idx_event_user_ts;index:idx_event_ts" json:"ts"`
	CreatedAt time.Time `json:"created_at"`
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
	UserID     uint       `gorm:"index:idx_pouch_user_kind;index:idx_pouch_user_status" json:"user_id"`
	Kind       string     `gorm:"size:16;index:idx_pouch_user_kind" json:"kind"` // daily | node | special
	Rarity     string     `gorm:"size:16" json:"rarity"`                         // normal | rare | limited
	SourceID   string     `gorm:"size:64" json:"source_id"`                     // template id or node id
	Title      string     `gorm:"size:128" json:"title"`
	Content    string     `gorm:"type:longtext" json:"content"` // structured JSON string
	Status     string     `gorm:"size:16;index:idx_pouch_user_status;index:idx_pouch_status_date" json:"status"` // pending | opened | archived
	OpenedAt   *time.Time `json:"opened_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	ForDate    string     `gorm:"size:16;index:idx_pouch_status_date" json:"for_date"` // YYYY-MM-DD, for daily pouch
	ShareToken string     `gorm:"size:64;index" json:"-"` // for reopening opened pouch
}

// PouchTemplate is the content pool for pouch generation.
type PouchTemplate struct {
	BaseModel
	Kind       string `gorm:"size:16;index:idx_tpl_kind_tags" json:"kind"`     // daily | special
	Rarity     string `gorm:"size:16" json:"rarity"`                             // normal | rare | limited
	Title      string `gorm:"size:128" json:"title"`
	Content    string `gorm:"type:longtext" json:"content"`                      // structured JSON: {core:[], tips:[], egg:{}}
	Tags       string `gorm:"size:256;index:idx_tpl_kind_tags" json:"tags"`      // csv for filtering
	ValidFrom  string `gorm:"size:16;index" json:"valid_from"`                   // YYYY-MM-DD
	ValidTo    string `gorm:"size:16;index" json:"valid_to"`                     // YYYY-MM-DD
	UsageCount int    `gorm:"default:0" json:"usage_count"`                      // for rotation analytics
	MaxUsage   int    `gorm:"default:0" json:"max_usage"`                        // 0 = unlimited
}

// ShareLog records share / invite events for analytics & reward.
type ShareLog struct {
	BaseModel
	UserID     uint   `gorm:"index:idx_share_user_kind;index:idx_share_user_target" json:"user_id"`
	Kind       string `gorm:"size:16;index:idx_share_user_kind;index:idx_share_kind_target" json:"kind"`       // pouch | invite | poster | invite_reward | duo_pouch
	Channel    string `gorm:"size:16;index" json:"channel"`                                                          // mp | h5
	TargetID   string `gorm:"size:64;index:idx_share_user_target;index:idx_share_kind_target" json:"target_id"` // pouch_id | invite_code | duo_pouch_id
	InviteeID  uint   `gorm:"index:idx_share_invitee;index:idx_share_user_target" json:"invitee_id"`             // invited user id (for invite)
	InviteeIP  string `gorm:"size:64" json:"invitee_ip,omitempty"`                                                  // for anti-fraud
	DeviceHash string `gorm:"size:64;index:idx_share_device_date" json:"device_hash,omitempty"`                  // device fingerprint for anti-fraud
	Rewarded   bool   `gorm:"default:false" json:"rewarded"`                                                         // whether reward has been given
	RewardType string `gorm:"size:16" json:"reward_type,omitempty"`                                                  // quota | duo_slot
}

// DuoPouch represents a two-person pouch for special events.
type DuoPouch struct {
	BaseModel
	EventID   string `gorm:"size:32;index:idx_duo_event" json:"event_id"`     // e.g., "valentine_2026"
	Title     string `gorm:"size:128" json:"title"`
	TemplateID uint   `gorm:"index" json:"template_id"`                       // PouchTemplate ID
	UserA     uint   `gorm:"index:idx_duo_user" json:"user_a"`               // inviter
	UserB     uint   `gorm:"index:idx_duo_user" json:"user_b"`               // invitee (0 if not joined)
	PouchAID  uint   `gorm:"index" json:"pouch_a_id"`                          // generated pouch for A
	PouchBID  uint   `gorm:"index" json:"pouch_b_id,omitempty"`                // generated pouch for B (0 if not generated)
	Status    string `gorm:"size:16;index" json:"status"`                      // pending | joined | opened | expired
	JoinedAt  *time.Time `json:"joined_at,omitempty"`
	ExpiredAt time.Time  `json:"expired_at"`                                      // event deadline
}
