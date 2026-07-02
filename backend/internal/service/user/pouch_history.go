package user

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/model"
)

// PouchHistoryService provides pouch history management.
type PouchHistoryService struct {
	db *gorm.DB
}

// NewPouchHistoryService creates a pouch history service.
func NewPouchHistoryService(db *gorm.DB) *PouchHistoryService {
	return &PouchHistoryService{db: db}
}

// ListPouches returns user's pouch history with filters and pagination.
func (s *PouchHistoryService) ListPouches(ctx context.Context, uid uint, kind, status string, page, pageSize int) ([]PouchHistoryItem, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	query := s.db.WithContext(ctx).Model(&model.Pouch{}).Where("user_id = ?", uid)

	if kind != "" {
		query = query.Where("kind = ?", kind)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var pouches []model.Pouch
	err := query.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&pouches).Error

	if err != nil {
		return nil, 0, err
	}

	// Get favorite status
	favMap := make(map[uint]bool)
	var favorites []model.PouchFavorite
	s.db.WithContext(ctx).Where("user_id = ?", uid).Find(&favorites)
	for _, f := range favorites {
		favMap[f.PouchID] = true
	}

	result := make([]PouchHistoryItem, len(pouches))
	for i, p := range pouches {
		result[i] = PouchHistoryItem{
			ID:         p.ID,
			Kind:       p.Kind,
			Title:      p.Title,
			Rarity:     p.Rarity,
			Status:     p.Status,
			ForDate:    p.ForDate,
			OpenedAt:   p.OpenedAt,
			CreatedAt:  p.CreatedAt,
			IsFavorite: favMap[p.ID],
		}
	}

	return result, total, nil
}

// ToggleFavorite toggles favorite status for a pouch.
func (s *PouchHistoryService) ToggleFavorite(ctx context.Context, uid, pouchID uint) (bool, error) {
	// Verify pouch belongs to user
	var pouch model.Pouch
	if err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", pouchID, uid).First(&pouch).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, errors.New("pouch not found")
		}
		return false, err
	}

	var fav model.PouchFavorite
	err := s.db.WithContext(ctx).Where("user_id = ? AND pouch_id = ?", uid, pouchID).First(&fav).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Add favorite
			fav = model.PouchFavorite{
				UserID:  uid,
				PouchID: pouchID,
			}
			if err := s.db.WithContext(ctx).Create(&fav).Error; err != nil {
				return false, err
			}
			return true, nil
		}
		return false, err
	}

	// Remove favorite
	if err := s.db.WithContext(ctx).Delete(&fav).Error; err != nil {
		return false, err
	}
	return false, nil
}

// DeletePouch soft-deletes a pouch from history (actually just marks as archived).
func (s *PouchHistoryService) DeletePouch(ctx context.Context, uid, pouchID uint) error {
	var pouch model.Pouch
	if err := s.db.WithContext(ctx).Where("id = ? AND user_id = ?", pouchID, uid).First(&pouch).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("pouch not found")
		}
		return err
	}

	// Actually delete the record (users can delete their own data)
	return s.db.WithContext(ctx).Delete(&pouch).Error
}

// GetFavorites returns all favorite pouches.
func (s *PouchHistoryService) GetFavorites(ctx context.Context, uid uint) ([]PouchHistoryItem, error) {
	var favorites []model.PouchFavorite
	if err := s.db.WithContext(ctx).Where("user_id = ?", uid).Find(&favorites).Error; err != nil {
		return nil, err
	}

	if len(favorites) == 0 {
		return []PouchHistoryItem{}, nil
	}

	pouchIDs := make([]uint, len(favorites))
	for i, f := range favorites {
		pouchIDs[i] = f.PouchID
	}

	var pouches []model.Pouch
	if err := s.db.WithContext(ctx).Where("id IN ?", pouchIDs).Find(&pouches).Error; err != nil {
		return nil, err
	}

	result := make([]PouchHistoryItem, len(pouches))
	for i, p := range pouches {
		result[i] = PouchHistoryItem{
			ID:         p.ID,
			Kind:       p.Kind,
			Title:      p.Title,
			Rarity:     p.Rarity,
			Status:     p.Status,
			ForDate:    p.ForDate,
			OpenedAt:   p.OpenedAt,
			CreatedAt:  p.CreatedAt,
			IsFavorite: true,
		}
	}

	return result, nil
}

// Types.
type PouchHistoryItem struct {
	ID         uint       `json:"id"`
	Kind       string     `json:"kind"`
	Title      string     `json:"title"`
	Rarity     string     `json:"rarity"`
	Status     string     `json:"status"`
	ForDate    string     `json:"for_date,omitempty"`
	OpenedAt   *time.Time `json:"opened_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	IsFavorite bool       `json:"is_favorite"`
}
