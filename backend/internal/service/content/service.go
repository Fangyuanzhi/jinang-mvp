// Package content provides content moderation services.
package content

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"github.com/jinang/mvp-backend/pkg/sensitive"
)

var (
	ErrSensitiveContent = errors.New("content contains sensitive words")
	ErrFinanceViolation = errors.New("finance compliance violation")
	ErrTicketViolation  = errors.New("ticket compliance violation")
	ErrLengthInvalid    = errors.New("content length invalid")
)

// Service provides content moderation.
type Service struct {
	filter *sensitive.Filter
	logger *zap.Logger
}

// NewService creates a content moderation service.
func NewService(logger *zap.Logger) *Service {
	f := &sensitive.Filter{}
	_ = f.Load() // Best-effort load
	return &Service{
		filter: f,
		logger: logger,
	}
}

// AuditResult contains audit outcome.
type AuditResult struct {
	Passed    bool
	Violation string
	Words     []string
}

// Audit checks content for sensitive words and compliance.
func (s *Service) Audit(ctx context.Context, title, content string) (*AuditResult, error) {
	// 1. Check length
	if !sensitive.ValidateLength(title, 1, 128) {
		return &AuditResult{Passed: false, Violation: "标题长度不合法 (1-128字符)"}, ErrLengthInvalid
	}
	if content != "" && !sensitive.ValidateLength(content, 0, 10000) {
		return &AuditResult{Passed: false, Violation: "内容长度超过限制 (10000字符)"}, ErrLengthInvalid
	}

	// 2. Check sensitive words
	combined := title + " " + content
	badWord := s.filter.Scan(combined)
	if badWord != "" {
		s.logger.Warn("sensitive word detected",
			zap.String("word", badWord),
			zap.String("title", title))
		return &AuditResult{
			Passed:    false,
			Violation: "包含敏感词: " + badWord,
			Words:     []string{badWord},
		}, ErrSensitiveContent
	}

	// 3. Check finance compliance
	if v := sensitive.CheckFinanceCompliance(title, content); v != "" {
		s.logger.Warn("finance compliance violation",
			zap.String("violation", v),
			zap.String("title", title))
		return &AuditResult{
			Passed:    false,
			Violation: v,
		}, ErrFinanceViolation
	}

	// 4. Check ticket compliance
	if v := sensitive.CheckTicketCompliance(title, content); v != "" {
		s.logger.Warn("ticket compliance violation",
			zap.String("violation", v),
			zap.String("title", title))
		return &AuditResult{
			Passed:    false,
			Violation: v,
		}, ErrTicketViolation
	}

	return &AuditResult{Passed: true}, nil
}

// AuditPouchContent specifically audits pouch content (titles and generated text).
func (s *Service) AuditPouchContent(ctx context.Context, title string, contentJSON string) (*AuditResult, error) {
	// For MVP, we just check the title and raw JSON string
	// In production, this would parse the JSON and check each field
	return s.Audit(ctx, title, contentJSON)
}
