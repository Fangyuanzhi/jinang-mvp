package user

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/model"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrInvalidNickname   = errors.New("invalid nickname")
	ErrAlreadyCancelled  = errors.New("account already has cancellation request")
	ErrNotInCancellation = errors.New("account not in cancellation status")
	ErrCancellationExpired = errors.New("cancellation request expired")
	ErrExportNotFound    = errors.New("export job not found")
)

// Service provides user center functionality.
type Service struct {
	db *gorm.DB
}

// NewService creates a user service.
func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// GetProfile returns user profile with preferences.
func (s *Service) GetProfile(ctx context.Context, uid uint) (*Profile, error) {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, uid).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	// Get or create preferences
	var prefs model.UserPreferences
	if err := s.db.WithContext(ctx).Where("user_id = ?", uid).First(&prefs).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			prefs = model.UserPreferences{
				UserID:       uid,
				NotifyDaily:  true,
				NotifyNode:   true,
				NotifyEmail:  false,
				Theme:        "light",
				Language:     "zh",
				PrivacyLevel: "normal",
			}
			s.db.WithContext(ctx).Create(&prefs)
		}
	}

	return &Profile{
		ID:           user.ID,
		Phone:        user.Phone,
		WxOpenID:     user.WxOpenID,
		Nickname:     user.Nickname,
		Avatar:       user.Avatar,
		Status:       user.Status,
		FreeQuota:    user.FreeQuota,
		InviteCode:   user.InviteCode,
		CreatedAt:    user.CreatedAt,
		Preferences:  prefs,
		CanCancel:    user.Status == 1 && user.CancelRequestedAt == nil,
	}, nil
}

// UpdateProfile updates user profile fields.
func (s *Service) UpdateProfile(ctx context.Context, uid uint, updates ProfileUpdate) error {
	if updates.Nickname != "" && len(updates.Nickname) > 64 {
		return ErrInvalidNickname
	}

	fields := map[string]interface{}{}
	if updates.Nickname != "" {
		fields["nickname"] = updates.Nickname
	}
	if updates.Avatar != "" {
		fields["avatar"] = updates.Avatar
	}

	if len(fields) == 0 {
		return nil
	}

	return s.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", uid).Updates(fields).Error
}

// GetPreferences returns user preferences.
func (s *Service) GetPreferences(ctx context.Context, uid uint) (*model.UserPreferences, error) {
	var prefs model.UserPreferences
	if err := s.db.WithContext(ctx).Where("user_id = ?", uid).First(&prefs).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Return defaults
			return &model.UserPreferences{
				UserID:       uid,
				NotifyDaily:  true,
				NotifyNode:   true,
				NotifyEmail:  false,
				Theme:        "light",
				Language:     "zh",
				PrivacyLevel: "normal",
			}, nil
		}
		return nil, err
	}
	return &prefs, nil
}

// UpdatePreferences updates user preferences.
func (s *Service) UpdatePreferences(ctx context.Context, uid uint, updates PreferencesUpdate) error {
	var prefs model.UserPreferences
	err := s.db.WithContext(ctx).Where("user_id = ?", uid).First(&prefs).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		// Create new
		prefs = model.UserPreferences{
			UserID: uid,
		}
	}

	if updates.NotifyDaily != nil {
		prefs.NotifyDaily = *updates.NotifyDaily
	}
	if updates.NotifyNode != nil {
		prefs.NotifyNode = *updates.NotifyNode
	}
	if updates.NotifyEmail != nil {
		prefs.NotifyEmail = *updates.NotifyEmail
	}
	if updates.Theme != "" {
		prefs.Theme = updates.Theme
	}
	if updates.Language != "" {
		prefs.Language = updates.Language
	}
	if updates.PrivacyLevel != "" {
		prefs.PrivacyLevel = updates.PrivacyLevel
	}

	if prefs.ID == 0 {
		return s.db.WithContext(ctx).Create(&prefs).Error
	}
	return s.db.WithContext(ctx).Save(&prefs).Error
}

// GetQuotaHistory returns quota change history.
func (s *Service) GetQuotaHistory(ctx context.Context, uid uint, page, pageSize int) ([]QuotaRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var total int64
	s.db.WithContext(ctx).Model(&model.QuotaHistory{}).Where("user_id = ?", uid).Count(&total)

	var records []model.QuotaHistory
	err := s.db.WithContext(ctx).
		Where("user_id = ?", uid).
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&records).Error

	result := make([]QuotaRecord, len(records))
	for i, r := range records {
		result[i] = QuotaRecord{
			ID:        r.ID,
			Change:    r.Change,
			Reason:    r.Reason,
			Detail:    r.Detail,
			Balance:   r.Balance,
			CreatedAt: r.CreatedAt,
		}
	}

	return result, total, err
}

// RequestCancellation initiates account cancellation (soft delete with 7-day grace).
func (s *Service) RequestCancellation(ctx context.Context, uid uint) error {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, uid).Error; err != nil {
		return err
	}

	if user.Status != 1 {
		return ErrAlreadyCancelled
	}

	if user.CancelRequestedAt != nil {
		return ErrAlreadyCancelled
	}

	now := time.Now()
	return s.db.WithContext(ctx).Model(&user).Updates(map[string]interface{}{
		"status":              9, // cancellation requested
		"cancel_requested_at": &now,
	}).Error
}

// RevokeCancellation revokes a pending cancellation request.
func (s *Service) RevokeCancellation(ctx context.Context, uid uint) error {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, uid).Error; err != nil {
		return err
	}

	if user.Status != 9 || user.CancelRequestedAt == nil {
		return ErrNotInCancellation
	}

	// Check if within 7 days
	if time.Since(*user.CancelRequestedAt) > 7*24*time.Hour {
		return ErrCancellationExpired
	}

	return s.db.WithContext(ctx).Model(&user).Updates(map[string]interface{}{
		"status":              1, // active
		"cancel_requested_at": nil,
	}).Error
}

// CreateExportJob creates a data export job.
func (s *Service) CreateExportJob(ctx context.Context, uid uint, format string) (*model.ExportJob, error) {
	if format != "json" && format != "csv" {
		format = "json"
	}

	job := model.ExportJob{
		UserID: uid,
		Status: "pending",
		Format: format,
	}

	if err := s.db.WithContext(ctx).Create(&job).Error; err != nil {
		return nil, err
	}

	return &job, nil
}

// GetExportStatus returns export job status.
func (s *Service) GetExportStatus(ctx context.Context, jobID, uid uint) (*model.ExportJob, error) {
	var job model.ExportJob
	if err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", jobID, uid).First(&job).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrExportNotFound
		}
		return nil, err
	}
	return &job, nil
}

// ListExportJobs returns user's export jobs.
func (s *Service) ListExportJobs(ctx context.Context, uid uint, limit int) ([]model.ExportJob, error) {
	if limit < 1 || limit > 50 {
		limit = 10
	}

	var jobs []model.ExportJob
	err := s.db.WithContext(ctx).
		Where("user_id = ?", uid).
		Order("created_at DESC").
		Limit(limit).
		Find(&jobs).Error

	return jobs, err
}

// Data types for export.

// ExportData contains all user data for export.
type ExportData struct {
	User        UserExport                `json:"user"`
	Preferences *model.UserPreferences    `json:"preferences,omitempty"`
	Contacts    []ContactExport           `json:"contacts"`
	Nodes       []NodeExport              `json:"nodes"`
	Pouches     []PouchExport             `json:"pouches"`
	ShareLogs   []ShareLogExport          `json:"share_logs"`
	ExportTime  time.Time                 `json:"export_time"`
	Version     string                    `json:"version"`
}

type UserExport struct {
	ID         uint      `json:"id"`
	Phone      *string   `json:"phone,omitempty"`
	Nickname   string    `json:"nickname"`
	Avatar     string    `json:"avatar"`
	CreatedAt  time.Time `json:"created_at"`
	InviteCode string    `json:"invite_code"`
}

type ContactExport struct {
	ID            uint   `json:"id"`
	Name          string `json:"name"`
	Relation      string `json:"relation"`
	BirthdayType  string `json:"birthday_type"`
	Birthday      string `json:"birthday"`
	Anniversary   string `json:"anniversary,omitempty"`
	Tags          string `json:"tags,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

type NodeExport struct {
	ID       uint   `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	NodeDate string `json:"node_date"`
	Lunar    bool   `json:"lunar"`
	LeadDays int    `json:"lead_days"`
}

type PouchExport struct {
	ID        uint      `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	Rarity    string    `json:"rarity"`
	Status    string    `json:"status"`
	ForDate   string    `json:"for_date,omitempty"`
	OpenedAt  *time.Time `json:"opened_at,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type ShareLogExport struct {
	ID        uint      `json:"id"`
	Kind      string    `json:"kind"`
	Channel   string    `json:"channel"`
	TargetID  string    `json:"target_id"`
	CreatedAt time.Time `json:"created_at"`
}

// GetExportData generates export data for a user.
func (s *Service) GetExportData(ctx context.Context, uid uint) (*ExportData, error) {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, uid).Error; err != nil {
		return nil, err
	}

	var preferences *model.UserPreferences
	s.db.WithContext(ctx).Where("user_id = ?", uid).First(&preferences)

	var contacts []model.Contact
	s.db.WithContext(ctx).Where("user_id = ?", uid).Find(&contacts)

	var nodes []model.CalendarNode
	s.db.WithContext(ctx).Where("user_id = ?", uid).Find(&nodes)

	var pouches []model.Pouch
	s.db.WithContext(ctx).Where("user_id = ?", uid).Find(&pouches)

	var shareLogs []model.ShareLog
	s.db.WithContext(ctx).Where("user_id = ?", uid).Find(&shareLogs)

	exportData := &ExportData{
		User: UserExport{
			ID:         user.ID,
			Phone:      user.Phone,
			Nickname:   user.Nickname,
			Avatar:     user.Avatar,
			CreatedAt:  user.CreatedAt,
			InviteCode: user.InviteCode,
		},
		Preferences: preferences,
		Contacts:    make([]ContactExport, len(contacts)),
		Nodes:       make([]NodeExport, len(nodes)),
		Pouches:     make([]PouchExport, len(pouches)),
		ShareLogs:   make([]ShareLogExport, len(shareLogs)),
		ExportTime:  time.Now(),
		Version:     "1.0",
	}

	for i, c := range contacts {
		exportData.Contacts[i] = ContactExport{
			ID:           c.ID,
			Name:         c.Name,
			Relation:     c.Relation,
			BirthdayType: c.BirthdayType,
			Birthday:     c.Birthday,
			Anniversary:  c.Anniversary,
			Tags:         c.Tags,
			CreatedAt:    c.CreatedAt,
		}
	}

	for i, n := range nodes {
		exportData.Nodes[i] = NodeExport{
			ID:       n.ID,
			Type:     n.Type,
			Title:    n.Title,
			NodeDate: n.NodeDate,
			Lunar:    n.Lunar,
			LeadDays: n.LeadDays,
		}
	}

	for i, p := range pouches {
		exportData.Pouches[i] = PouchExport{
			ID:        p.ID,
			Kind:      p.Kind,
			Title:     p.Title,
			Rarity:    p.Rarity,
			Status:    p.Status,
			ForDate:   p.ForDate,
			OpenedAt:  p.OpenedAt,
			CreatedAt: p.CreatedAt,
		}
	}

	for i, s := range shareLogs {
		exportData.ShareLogs[i] = ShareLogExport{
			ID:        s.ID,
			Kind:      s.Kind,
			Channel:   s.Channel,
			TargetID:  s.TargetID,
			CreatedAt: s.CreatedAt,
		}
	}

	return exportData, nil
}

// Types.
type Profile struct {
	ID                uint                   `json:"id"`
	Phone             *string                `json:"phone,omitempty"`
	WxOpenID          string                 `json:"wx_open_id,omitempty"`
	Nickname          string                 `json:"nickname"`
	Avatar            string                 `json:"avatar"`
	Status            uint8                  `json:"status"`
	FreeQuota         int                    `json:"free_quota"`
	InviteCode        string                 `json:"invite_code"`
	CreatedAt         time.Time              `json:"created_at"`
	Preferences       model.UserPreferences  `json:"preferences"`
	CanCancel         bool                   `json:"can_cancel"`
	CancelRequestedAt *time.Time             `json:"cancel_requested_at,omitempty"`
}

type ProfileUpdate struct {
	Nickname string `json:"nickname,omitempty"`
	Avatar   string `json:"avatar,omitempty"`
}

type PreferencesUpdate struct {
	NotifyDaily  *bool   `json:"notify_daily,omitempty"`
	NotifyNode   *bool   `json:"notify_node,omitempty"`
	NotifyEmail  *bool   `json:"notify_email,omitempty"`
	Theme        string  `json:"theme,omitempty"`
	Language     string  `json:"language,omitempty"`
	PrivacyLevel string  `json:"privacy_level,omitempty"`
}

type QuotaRecord struct {
	ID        uint      `json:"id"`
	Change    int       `json:"change"`
	Reason    string    `json:"reason"`
	Detail    string    `json:"detail"`
	Balance   int       `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}
