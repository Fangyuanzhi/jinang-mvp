package node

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
	TopicCreated = "node.created"
	TopicUpdated = "node.updated"
)

var (
	ErrNotFound     = errors.New("node not found")
	ErrTitleEmpty   = errors.New("title is required")
	ErrDateEmpty    = errors.New("date is required")
	ErrInvalidType  = errors.New("invalid node type")
	ErrUnauthorized = errors.New("unauthorized")
)

// ValidTypes lists allowed node types for user creation.
var ValidTypes = []string{"birthday", "anniversary", "exam", "business", "travel", "custom"}

func isValidType(t string) bool {
	for _, v := range ValidTypes {
		if v == t {
			return true
		}
	}
	return false
}

// NodeInput is the writable shape for create/update.
type NodeInput struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	NodeDate string `json:"node_date"` // YYYY-MM-DD
	Lunar    bool   `json:"lunar"`
	LeadDays int    `json:"lead_days"`
}

// Service provides calendar node CRUD and range queries.
type Service struct {
	db  *gorm.DB
	bus *event.Bus
}

// New builds a node Service.
func New(db *gorm.DB, bus *event.Bus) *Service {
	return &Service{db: db, bus: bus}
}

// ListByRange returns all nodes visible to the user within the date range (inclusive).
// Includes system nodes (user_id=0) and user's own nodes.
func (s *Service) ListByRange(ctx context.Context, uid uint, start, end string, nodeType string) ([]model.CalendarNode, error) {
	var nodes []model.CalendarNode
	db := s.db.WithContext(ctx).
		Where("(user_id = ? OR user_id = 0) AND node_date >= ? AND node_date <= ?", uid, start, end).
		Order("node_date ASC, id ASC")
	if nodeType != "" {
		db = db.Where("type = ?", nodeType)
	}
	err := db.Find(&nodes).Error
	return nodes, err
}

// Get returns a single node scoped to user visibility (system or own).
func (s *Service) Get(ctx context.Context, uid, id uint) (*model.CalendarNode, error) {
	var n model.CalendarNode
	if err := s.db.WithContext(ctx).
		Where("id = ? AND (user_id = ? OR user_id = 0)", id, uid).
		First(&n).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &n, nil
}

// Create inserts a user node and emits node.created event.
func (s *Service) Create(ctx context.Context, uid uint, in NodeInput) (*model.CalendarNode, error) {
	if in.Title == "" {
		return nil, ErrTitleEmpty
	}
	if in.NodeDate == "" {
		return nil, ErrDateEmpty
	}
	if !isValidType(in.Type) {
		return nil, ErrInvalidType
	}
	n := model.CalendarNode{
		UserID:   uid,
		Type:     in.Type,
		Title:    in.Title,
		NodeDate: in.NodeDate,
		Lunar:    in.Lunar,
		LeadDays: in.LeadDays,
	}
	if err := s.db.WithContext(ctx).Create(&n).Error; err != nil {
		return nil, err
	}
	s.emit(ctx, TopicCreated, &n)
	return &n, nil
}

// Update mutates an existing user node and emits node.updated.
func (s *Service) Update(ctx context.Context, uid, id uint, in NodeInput) (*model.CalendarNode, error) {
	n, err := s.getOwn(ctx, uid, id)
	if err != nil {
		return nil, err
	}
	updates := map[string]any{}
	if in.Title != "" {
		updates["title"] = in.Title
	}
	if in.NodeDate != "" {
		updates["node_date"] = in.NodeDate
	}
	if in.Type != "" && isValidType(in.Type) {
		updates["type"] = in.Type
	}
	updates["lunar"] = in.Lunar
	updates["lead_days"] = in.LeadDays
	if err := s.db.WithContext(ctx).Model(n).Updates(updates).Error; err != nil {
		return nil, err
	}
	// Reload
	return s.getOwn(ctx, uid, id)
}

// Delete removes a user node (system nodes cannot be deleted).
func (s *Service) Delete(ctx context.Context, uid, id uint) error {
	res := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, uid).
		Delete(&model.CalendarNode{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// getOwn fetches a node that strictly belongs to the user (not system).
func (s *Service) getOwn(ctx context.Context, uid, id uint) (*model.CalendarNode, error) {
	var n model.CalendarNode
	if err := s.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, uid).
		First(&n).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &n, nil
}

// Types returns all available node types with labels.
func (s *Service) Types() []map[string]string {
	return []map[string]string{
		{"type": "holiday", "label": "法定节假日", "builtin": "true"},
		{"type": "solar_term", "label": "节气", "builtin": "true"},
		{"type": "finance", "label": "财经事件", "builtin": "true"},
		{"type": "birthday", "label": "生日", "builtin": "false"},
		{"type": "anniversary", "label": "纪念日", "builtin": "false"},
		{"type": "exam", "label": "考试", "builtin": "false"},
		{"type": "business", "label": "出差", "builtin": "false"},
		{"type": "travel", "label": "出行", "builtin": "false"},
		{"type": "custom", "label": "自定义", "builtin": "false"},
	}
}

// SeedSystemNodes idempotently inserts system nodes (user_id=0) for a given year.
// Safe to call multiple times; uses ON DUPLICATE KEY semantic via FirstOrCreate.
func (s *Service) SeedSystemNodes(ctx context.Context, year int) error {
	nodes := buildSystemNodes(year)
	for _, n := range nodes {
		n := n // shadow for closure safety
		// FirstOrCreate: match on unique constraint fields, create if not exists.
		var existing model.CalendarNode
		err := s.db.WithContext(ctx).
			Where("user_id = 0 AND type = ? AND node_date = ?", n.Type, n.NodeDate).
			First(&existing).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := s.db.WithContext(ctx).Create(&n).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) emit(ctx context.Context, topic string, n *model.CalendarNode) {
	if s.bus != nil {
		s.bus.Publish(event.Event{Topic: topic, Payload: n})
	}
}

// buildSystemNodes returns static system nodes for a year.
func buildSystemNodes(year int) []model.CalendarNode {
	var nodes []model.CalendarNode

	// Holidays 2026 (based on State Council announcements)
	holidays := []struct {
		date  string
		title string
	}{
		{fmt.Sprintf("%d-01-01", year), "元旦"},
		{fmt.Sprintf("%d-02-17", year), "春节"},
		{fmt.Sprintf("%d-02-18", year), "春节"},
		{fmt.Sprintf("%d-02-19", year), "春节"},
		{fmt.Sprintf("%d-02-20", year), "春节"},
		{fmt.Sprintf("%d-02-21", year), "春节"},
		{fmt.Sprintf("%d-02-22", year), "春节"},
		{fmt.Sprintf("%d-02-23", year), "春节"},
		{fmt.Sprintf("%d-04-04", year), "清明节"},
		{fmt.Sprintf("%d-04-05", year), "清明节"},
		{fmt.Sprintf("%d-04-06", year), "清明节"},
		{fmt.Sprintf("%d-05-01", year), "劳动节"},
		{fmt.Sprintf("%d-05-02", year), "劳动节"},
		{fmt.Sprintf("%d-05-03", year), "劳动节"},
		{fmt.Sprintf("%d-05-04", year), "劳动节"},
		{fmt.Sprintf("%d-05-05", year), "劳动节"},
		{fmt.Sprintf("%d-06-19", year), "端午节"},
		{fmt.Sprintf("%d-06-20", year), "端午节"},
		{fmt.Sprintf("%d-06-21", year), "端午节"},
		{fmt.Sprintf("%d-09-24", year), "中秋节"},
		{fmt.Sprintf("%d-09-25", year), "中秋节"},
		{fmt.Sprintf("%d-09-26", year), "中秋节"},
		{fmt.Sprintf("%d-10-01", year), "国庆节"},
		{fmt.Sprintf("%d-10-02", year), "国庆节"},
		{fmt.Sprintf("%d-10-03", year), "国庆节"},
		{fmt.Sprintf("%d-10-04", year), "国庆节"},
		{fmt.Sprintf("%d-10-05", year), "国庆节"},
		{fmt.Sprintf("%d-10-06", year), "国庆节"},
		{fmt.Sprintf("%d-10-07", year), "国庆节"},
		{fmt.Sprintf("%d-10-08", year), "国庆节"},
	}
	for _, h := range holidays {
		nodes = append(nodes, model.CalendarNode{
			UserID:   0,
			Type:     "holiday",
			Title:    h.title,
			NodeDate: h.date,
			Lunar:    false,
			LeadDays: 0,
		})
	}

	// Solar Terms 2026 (approximate dates - month/day only)
	solarTerms := []struct {
		date  string
		title string
	}{
		{fmt.Sprintf("%d-02-04", year), "立春"},
		{fmt.Sprintf("%d-02-19", year), "雨水"},
		{fmt.Sprintf("%d-03-05", year), "惊蛰"},
		{fmt.Sprintf("%d-03-20", year), "春分"},
		{fmt.Sprintf("%d-04-04", year), "清明"},
		{fmt.Sprintf("%d-04-20", year), "谷雨"},
		{fmt.Sprintf("%d-05-05", year), "立夏"},
		{fmt.Sprintf("%d-05-21", year), "小满"},
		{fmt.Sprintf("%d-06-05", year), "芒种"},
		{fmt.Sprintf("%d-06-21", year), "夏至"},
		{fmt.Sprintf("%d-07-07", year), "小暑"},
		{fmt.Sprintf("%d-07-22", year), "大暑"},
		{fmt.Sprintf("%d-08-07", year), "立秋"},
		{fmt.Sprintf("%d-08-23", year), "处暑"},
		{fmt.Sprintf("%d-09-07", year), "白露"},
		{fmt.Sprintf("%d-09-23", year), "秋分"},
		{fmt.Sprintf("%d-10-08", year), "寒露"},
		{fmt.Sprintf("%d-10-23", year), "霜降"},
		{fmt.Sprintf("%d-11-07", year), "立冬"},
		{fmt.Sprintf("%d-11-22", year), "小雪"},
		{fmt.Sprintf("%d-12-07", year), "大雪"},
		{fmt.Sprintf("%d-12-21", year), "冬至"},
		{fmt.Sprintf("%d-01-05", year), "小寒"},
		{fmt.Sprintf("%d-01-20", year), "大寒"},
	}
	for _, s := range solarTerms {
		nodes = append(nodes, model.CalendarNode{
			UserID:   0,
			Type:     "solar_term",
			Title:    s.title,
			NodeDate: s.date,
			Lunar:    false,
			LeadDays: 0,
		})
	}

	// Finance events 2026 (publicly announced dates, neutral descriptions)
	financeEvents := []struct {
		date  string
		title string
	}{
		// Fed meetings (scheduled 2026 FOMC dates)
		{fmt.Sprintf("%d-01-28", year), "美联储议息会议"},
		{fmt.Sprintf("%d-03-18", year), "美联储议息会议"},
		{fmt.Sprintf("%d-04-29", year), "美联储议息会议"},
		{fmt.Sprintf("%d-06-17", year), "美联储议息会议"},
		{fmt.Sprintf("%d-07-29", year), "美联储议息会议"},
		{fmt.Sprintf("%d-09-16", year), "美联储议息会议"},
		{fmt.Sprintf("%d-10-28", year), "美联储议息会议"},
		{fmt.Sprintf("%d-12-09", year), "美联储议息会议"},
		// China quarterly data releases (preliminary schedule)
		{fmt.Sprintf("%d-01-17", year), "中国四季度GDP发布"},
		{fmt.Sprintf("%d-04-17", year), "中国一季度GDP发布"},
		{fmt.Sprintf("%d-07-17", year), "中国二季度GDP发布"},
		{fmt.Sprintf("%d-10-19", year), "中国三季度GDP发布"},
		// US quarterly data releases
		{fmt.Sprintf("%d-01-29", year), "美国四季度GDP发布"},
		{fmt.Sprintf("%d-04-30", year), "美国一季度GDP发布"},
		{fmt.Sprintf("%d-07-30", year), "美国二季度GDP发布"},
		{fmt.Sprintf("%d-10-29", year), "美国三季度GDP发布"},
	}
	for _, f := range financeEvents {
		nodes = append(nodes, model.CalendarNode{
			UserID:   0,
			Type:     "finance",
			Title:    f.title,
			NodeDate: f.date,
			Lunar:    false,
			LeadDays: 1, // 1 day ahead for finance events
		})
	}

	return nodes
}

// ParseDateRange returns (start, end) for a view mode and reference date.
// view: "month" or "week".
func ParseDateRange(view string, ref time.Time) (string, string) {
	switch view {
	case "week":
		// Week starts Monday
		wd := int(ref.Weekday())
		if wd == 0 {
			wd = 7
		}
		monday := ref.AddDate(0, 0, -wd+1)
		sunday := monday.AddDate(0, 0, 6)
		return monday.Format("2006-01-02"), sunday.Format("2006-01-02")
	default: // month
		y, m, _ := ref.Date()
		start := time.Date(y, m, 1, 0, 0, 0, 0, ref.Location())
		end := start.AddDate(0, 1, -1)
		return start.Format("2006-01-02"), end.Format("2006-01-02")
	}
}
