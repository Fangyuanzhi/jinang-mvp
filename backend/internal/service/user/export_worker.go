package user

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/model"
)

// ExportWorker handles async data export jobs.
type ExportWorker struct {
	db     *gorm.DB
	logger *zap.Logger
	// ossClient OSSClient // TODO: inject OSS client when available
}

// NewExportWorker creates an export worker.
func NewExportWorker(db *gorm.DB, logger *zap.Logger) *ExportWorker {
	return &ExportWorker{
		db:     db,
		logger: logger,
	}
}

// ProcessJob processes a pending export job.
func (w *ExportWorker) ProcessJob(ctx context.Context, jobID uint) error {
	var job model.ExportJob
	if err := w.db.WithContext(ctx).First(&job, jobID).Error; err != nil {
		return err
	}

	if job.Status != "pending" {
		return fmt.Errorf("job not in pending status: %s", job.Status)
	}

	// Mark as processing
	now := time.Now()
	w.db.WithContext(ctx).Model(&job).Updates(map[string]interface{}{
		"status":     "processing",
		"started_at": &now,
	})

	// Get export data
	svc := NewService(w.db)
	data, err := svc.GetExportData(ctx, job.UserID)
	if err != nil {
		w.failJob(ctx, jobID, err.Error())
		return err
	}

	// Generate file content
	var content []byte
	var filename string
	if job.Format == "csv" {
		content, filename, err = w.generateCSV(data)
	} else {
		content, filename, err = w.generateJSON(data)
	}

	if err != nil {
		w.failJob(ctx, jobID, err.Error())
		return err
	}

	// TODO: Upload to OSS and get URL
	// For MVP, we simulate with a placeholder URL
	ossURL := fmt.Sprintf("https://jinang-oss.example.com/exports/%s?token=encrypted_token", filename)

	// Mark as completed
	finishedAt := time.Now()
	expiresAt := finishedAt.Add(7 * 24 * time.Hour) // 7 days validity
	w.db.WithContext(ctx).Model(&model.ExportJob{}).Where("id = ?", jobID).Updates(map[string]interface{}{
		"status":      "completed",
		"oss_url":     ossURL,
		"file_size":   len(content),
		"finished_at": &finishedAt,
		"expires_at":  &expiresAt,
	})

	w.logger.Info("export job completed",
		zap.Uint("job_id", jobID),
		zap.Uint("user_id", job.UserID),
		zap.String("format", job.Format),
		zap.Int("size", len(content)),
	)

	return nil
}

// failJob marks a job as failed.
func (w *ExportWorker) failJob(ctx context.Context, jobID uint, errMsg string) {
	finishedAt := time.Now()
	w.db.WithContext(ctx).Model(&model.ExportJob{}).Where("id = ?", jobID).Updates(map[string]interface{}{
		"status":      "failed",
		"error_msg":   errMsg,
		"finished_at": &finishedAt,
	})
	w.logger.Error("export job failed", zap.Uint("job_id", jobID), zap.String("error", errMsg))
}

// generateJSON generates JSON export file.
func (w *ExportWorker) generateJSON(data *ExportData) ([]byte, string, error) {
	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("jinang_export_%d_%s.json", data.User.ID, time.Now().Format("20060102_150405"))
	return content, filename, nil
}

// generateCSV generates CSV export file (contacts and pouches only for CSV).
func (w *ExportWorker) generateCSV(data *ExportData) ([]byte, string, error) {
	var buf strings.Builder
	writer := csv.NewWriter(&buf)

	// Header
	writer.Write([]string{"Type", "ID", "Name/Title", "Details", "Created At"})

	// Contacts
	for _, c := range data.Contacts {
		details := fmt.Sprintf("Relation: %s, Birthday: %s %s", c.Relation, c.BirthdayType, c.Birthday)
		if c.Anniversary != "" {
			details += ", Anniversary: " + c.Anniversary
		}
		writer.Write([]string{
			"Contact",
			strconv.FormatUint(uint64(c.ID), 10),
			c.Name,
			details,
			c.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	// Nodes
	for _, n := range data.Nodes {
		details := fmt.Sprintf("Type: %s, Date: %s", n.Type, n.NodeDate)
		if n.Lunar {
			details += " (Lunar)"
		}
		writer.Write([]string{
			"Node",
			strconv.FormatUint(uint64(n.ID), 10),
			n.Title,
			details,
			"", // nodes don't have created_at in export
		})
	}

	// Pouches
	for _, p := range data.Pouches {
		details := fmt.Sprintf("Kind: %s, Rarity: %s, Status: %s", p.Kind, p.Rarity, p.Status)
		if p.ForDate != "" {
			details += ", For: " + p.ForDate
		}
		createdAt := p.CreatedAt.Format("2006-01-02 15:04:05")
		writer.Write([]string{
			"Pouch",
			strconv.FormatUint(uint64(p.ID), 10),
			p.Title,
			details,
			createdAt,
		})
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("jinang_export_%d_%s.csv", data.User.ID, time.Now().Format("20060102_150405"))
	return []byte(buf.String()), filename, nil
}

// CleanupExpiredJobs deletes expired export jobs and their files.
func (w *ExportWorker) CleanupExpiredJobs(ctx context.Context) error {
	var jobs []model.ExportJob
	if err := w.db.WithContext(ctx).
		Where("status = ? AND expires_at < ?", "completed", time.Now()).
		Find(&jobs).Error; err != nil {
		return err
	}

	for _, job := range jobs {
		// TODO: Delete from OSS
		// For now, just mark as expired
		w.db.WithContext(ctx).Model(&job).Update("status", "expired")
		w.logger.Info("export job expired", zap.Uint("job_id", job.ID))
	}

	return nil
}

// ProcessPendingJobs processes all pending jobs (for cron).
func (w *ExportWorker) ProcessPendingJobs(ctx context.Context, limit int) error {
	if limit < 1 || limit > 100 {
		limit = 10
	}

	var jobs []model.ExportJob
	if err := w.db.WithContext(ctx).
		Where("status = ?", "pending").
		Order("created_at ASC").
		Limit(limit).
		Find(&jobs).Error; err != nil {
		return err
	}

	for _, job := range jobs {
		if err := w.ProcessJob(ctx, job.ID); err != nil {
			w.logger.Error("failed to process export job", zap.Uint("job_id", job.ID), zap.Error(err))
		}
	}

	return nil
}
