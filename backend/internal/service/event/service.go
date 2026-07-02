// Package event provides analytics event tracking.
package event

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jinang/mvp-backend/internal/model"
)

// Service provides event tracking and storage.
type Service struct {
	db         *gorm.DB
	logger     *zap.Logger
	buffer     []model.Event
	bufferMu   sync.Mutex
	flushSize  int
	flushInterval time.Duration
}

// NewService creates an event tracking service.
func NewService(db *gorm.DB, logger *zap.Logger) *Service {
	s := &Service{
		db:            db,
		logger:        logger,
		buffer:        make([]model.Event, 0, 100),
		flushSize:     50,
		flushInterval: 10 * time.Second,
	}
	// Start background flush
	go s.backgroundFlush()
	return s
}

// Track records a single event.
func (s *Service) Track(ctx context.Context, name string, props map[string]interface{}, userID *uint, anonID, ip, ua string) error {
	propsJSON, _ := json.Marshal(props)

	event := model.Event{
		Name:   name,
		Props:  string(propsJSON),
		UserID: userID,
		AnonID: anonID,
		IP:     ip,
		UA:     ua,
		TS:     time.Now().UnixMilli(),
	}

	s.bufferMu.Lock()
	s.buffer = append(s.buffer, event)
	shouldFlush := len(s.buffer) >= s.flushSize
	s.bufferMu.Unlock()

	if shouldFlush {
		return s.Flush(ctx)
	}
	return nil
}

// TrackBatch records multiple events at once.
func (s *Service) TrackBatch(ctx context.Context, events []EventInput) error {
	if len(events) == 0 {
		return nil
	}

	now := time.Now().UnixMilli()
	models := make([]model.Event, len(events))
	for i, e := range events {
		propsJSON, _ := json.Marshal(e.Props)
		var uid *uint
		if e.UserID != nil && *e.UserID > 0 {
			uid = e.UserID
		}
		models[i] = model.Event{
			Name:   e.Name,
			Props:  string(propsJSON),
			UserID: uid,
			AnonID: e.AnonID,
			IP:     e.IP,
			UA:     e.UA,
			TS:     now,
		}
	}

	s.bufferMu.Lock()
	s.buffer = append(s.buffer, models...)
	s.bufferMu.Unlock()

	return s.Flush(ctx)
}

// Flush writes buffered events to database.
func (s *Service) Flush(ctx context.Context) error {
	s.bufferMu.Lock()
	if len(s.buffer) == 0 {
		s.bufferMu.Unlock()
		return nil
	}
	toFlush := make([]model.Event, len(s.buffer))
	copy(toFlush, s.buffer)
	s.buffer = s.buffer[:0]
	s.bufferMu.Unlock()

	err := s.db.WithContext(ctx).Clauses(clause.OnConflict{
		DoNothing: true,
	}).CreateInBatches(toFlush, 100).Error

	if err != nil {
		s.logger.Error("failed to flush events", zap.Error(err), zap.Int("count", len(toFlush)))
		// Put back into buffer for retry
		s.bufferMu.Lock()
		s.buffer = append(toFlush, s.buffer...)
		if len(s.buffer) > 1000 {
			// Truncate if too large to prevent memory leak
			s.buffer = s.buffer[:1000]
		}
		s.bufferMu.Unlock()
		return err
	}

	s.logger.Debug("events flushed", zap.Int("count", len(toFlush)))
	return nil
}

// backgroundFlush periodically flushes events.
func (s *Service) backgroundFlush() {
	ticker := time.NewTicker(s.flushInterval)
	defer ticker.Stop()

	for range ticker.C {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := s.Flush(ctx); err != nil {
			s.logger.Error("background flush failed", zap.Error(err))
		}
		cancel()
	}
}

// QueryMetrics returns simple aggregated metrics.
func (s *Service) QueryMetrics(ctx context.Context, metric string, from, to time.Time) (interface{}, error) {
	switch metric {
	case "event_count":
		return s.queryEventCount(ctx, from, to)
	case "user_active":
		return s.queryActiveUsers(ctx, from, to)
	case "event_trend":
		return s.queryEventTrend(ctx, from, to)
	default:
		return nil, errors.New("unknown metric")
	}
}

func (s *Service) queryEventCount(ctx context.Context, from, to time.Time) (map[string]int64, error) {
	type Result struct {
		Name  string
		Count int64
	}

	var results []Result
	err := s.db.WithContext(ctx).
		Model(&model.Event{}).
		Select("name, COUNT(*) as count").
		Where("ts >= ? AND ts <= ?", from.UnixMilli(), to.UnixMilli()).
		Group("name").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Name] = r.Count
	}
	return counts, nil
}

func (s *Service) queryActiveUsers(ctx context.Context, from, to time.Time) (int64, error) {
	var count int64
	err := s.db.WithContext(ctx).
		Model(&model.Event{}).
		Where("ts >= ? AND ts <= ?", from.UnixMilli(), to.UnixMilli()).
		Where("user_id IS NOT NULL").
		Distinct("user_id").
		Count(&count).Error
	return count, err
}

func (s *Service) queryEventTrend(ctx context.Context, from, to time.Time) ([]TrendPoint, error) {
	type Result struct {
		Date  string
		Count int64
	}

	// MySQL specific date formatting
	var results []Result
	err := s.db.WithContext(ctx).
		Model(&model.Event{}).
		Select("DATE(FROM_UNIXTIME(ts/1000)) as date, COUNT(*) as count").
		Where("ts >= ? AND ts <= ?", from.UnixMilli(), to.UnixMilli()).
		Group("DATE(FROM_UNIXTIME(ts/1000))").
		Order("date").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	points := make([]TrendPoint, len(results))
	for i, r := range results {
		points[i] = TrendPoint{Date: r.Date, Count: r.Count}
	}
	return points, nil
}

// EventInput represents a single event to track.
type EventInput struct {
	Name   string                 `json:"name"`
	Props  map[string]interface{} `json:"props,omitempty"`
	UserID *uint                  `json:"user_id,omitempty"`
	AnonID string                 `json:"anon_id,omitempty"`
	IP     string                 `json:"ip"`
	UA     string                 `json:"ua,omitempty"`
	TS     int64                  `json:"ts"`
}

// TrendPoint represents a single day in trend data.
type TrendPoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}
