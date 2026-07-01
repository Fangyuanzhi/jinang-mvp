package pouch

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/model"
)

// DailyGenerator handles daily pouch generation from templates.
type DailyGenerator struct {
	db  *gorm.DB
	rdb *redis.Client
	log *zap.Logger
}

// NewDailyGenerator creates a daily generator.
func NewDailyGenerator(db *gorm.DB, rdb *redis.Client, log *zap.Logger) *DailyGenerator {
	return &DailyGenerator{db: db, rdb: rdb, log: log}
}

// GenerateForAllUsers generates daily pouches for all users (called by cron).
func (g *DailyGenerator) GenerateForAllUsers(ctx context.Context, today string) error {
	// Get all active users
	var users []model.User
	if err := g.db.WithContext(ctx).Where("status = ?", 1).Find(&users).Error; err != nil {
		return fmt.Errorf("fetch users: %w", err)
	}

	// Process in batches to avoid long transactions
	const batchSize = 1000
	for i := 0; i < len(users); i += batchSize {
		end := i + batchSize
		if end > len(users) {
			end = len(users)
		}
		batch := users[i:end]
		if err := g.generateBatch(ctx, batch, today); err != nil {
			g.log.Error("generate daily batch failed", zap.Int("batch_start", i), zap.Error(err))
			// Continue with next batch
		}
	}

	return nil
}

// generateBatch processes one batch of users.
func (g *DailyGenerator) generateBatch(ctx context.Context, users []model.User, today string) error {
	// Get available templates for today
	templates, err := g.getTemplates(ctx, today)
	if err != nil {
		return fmt.Errorf("get templates: %w", err)
	}
	if len(templates) == 0 {
		g.log.Warn("no available templates for daily pouch", zap.String("date", today))
		return nil
	}

	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, user := range users {
			// Skip if already has daily for today
			var existing int64
			tx.Model(&model.Pouch{}).
				Where("user_id = ? AND kind = ? AND for_date = ?", user.ID, KindDaily, today).
				Count(&existing)
			if existing > 0 {
				continue
			}

			// Select template based on user tags/preferences (simplified: random)
			tpl := g.selectTemplate(templates, user)

			// Build content
			content := g.buildContent(tpl)
			contentJSON, _ := json.Marshal(content)

			// Create pouch
			pouch := model.Pouch{
				UserID:    user.ID,
				Kind:      KindDaily,
				Rarity:    tpl.Rarity,
				SourceID:  fmt.Sprintf("tpl:%d", tpl.ID),
				Title:     tpl.Title,
				Content:   string(contentJSON),
				Status:    StatusPending,
				ForDate:   today,
			}
			if err := tx.Create(&pouch).Error; err != nil {
				g.log.Error("create daily pouch", zap.Uint("user_id", user.ID), zap.Error(err))
				continue
			}

			// Increment template usage
			tx.Model(&model.PouchTemplate{}).
				Where("id = ?", tpl.ID).
				Update("usage_count", gorm.Expr("usage_count + 1"))
		}
		return nil
	})
}

// getTemplates returns available templates for today, using Redis cache.
func (g *DailyGenerator) getTemplates(ctx context.Context, today string) ([]model.PouchTemplate, error) {
	cacheKey := "tpl:daily"

	// Try cache first
	if g.rdb != nil {
		cached, err := g.rdb.Get(ctx, cacheKey).Result()
		if err == nil && cached != "" {
			// Cache hit - parse and return
			var tpls []model.PouchTemplate
			if err := json.Unmarshal([]byte(cached), &tpls); err == nil {
				return g.filterValid(tpls, today), nil
			}
		}
	}

	// Cache miss - query DB
	var tpls []model.PouchTemplate
	if err := g.db.WithContext(ctx).
		Where("kind = ? AND (valid_from IS NULL OR valid_from <= ?) AND (valid_to IS NULL OR valid_to >= ?)",
			KindDaily, today, today).
		Where("max_usage = 0 OR usage_count < max_usage").
		Find(&tpls).Error; err != nil {
		return nil, err
	}

	// Cache to Redis
	if g.rdb != nil && len(tpls) > 0 {
		data, _ := json.Marshal(tpls)
		g.rdb.Set(ctx, cacheKey, data, 10*time.Minute)
	}

	return g.filterValid(tpls, today), nil
}

// filterValid removes templates that reached max usage.
func (g *DailyGenerator) filterValid(tpls []model.PouchTemplate, today string) []model.PouchTemplate {
	var valid []model.PouchTemplate
	for _, t := range tpls {
		if t.MaxUsage > 0 && t.UsageCount >= t.MaxUsage {
			continue
		}
		valid = append(valid, t)
	}
	return valid
}

// selectTemplate picks a template (random with rarity weighting).
func (g *DailyGenerator) selectTemplate(tpls []model.PouchTemplate, user model.User) *model.PouchTemplate {
	if len(tpls) == 0 {
		return nil
	}

	// Simple random selection with weights
	// normal=70%, rare=25%, limited=5%
	weights := map[string]int{
		RarityNormal:  70,
		RarityRare:    25,
		RarityLimited: 5,
	}

	// Filter by user's preference tags if available
	candidates := g.filterByTags(tpls, user)
	if len(candidates) == 0 {
		candidates = tpls
	}

	// Weighted random
	total := 0
	for _, t := range candidates {
		w := weights[t.Rarity]
		if w == 0 {
			w = 10 // default weight
		}
		total += w
	}

	pick, _ := rand.Int(rand.Reader, big.NewInt(int64(total)))
	accum := 0
	for i := range candidates {
		w := weights[candidates[i].Rarity]
		if w == 0 {
			w = 10
		}
		accum += w
		if int64(accum) > pick.Int64() {
			return &candidates[i]
		}
	}

	return &candidates[0]
}

// filterByTags filters templates matching user preferences.
func (g *DailyGenerator) filterByTags(tpls []model.PouchTemplate, user model.User) []model.PouchTemplate {
	// For MVP, no user preference stored yet - return all
	// In V2, would filter by user.Tags matching template.Tags
	return tpls
}

// buildContent assembles final content from template.
func (g *DailyGenerator) buildContent(tpl *model.PouchTemplate) *Content {
	var tplContent Content
	json.Unmarshal([]byte(tpl.Content), &tplContent)

	// Add slight variation to tips if multiple available
	if len(tplContent.Tips) > 2 {
		// Keep 2-3 random tips
		keep := 2 + fastRand(2)
		if len(tplContent.Tips) > keep {
			tplContent.Tips = tplContent.Tips[:keep]
		}
	}

	return &tplContent
}

// SeedDailyTemplates inserts initial daily pouch templates.
func (g *DailyGenerator) SeedDailyTemplates(ctx context.Context) error {
	templates := []model.PouchTemplate{
		{
			Kind:     KindDaily,
			Rarity:   RarityNormal,
			Title:    "今日运势",
			Tags:     "fortune,daily",
			Content:  `{"core":["今日宜保持平常心","午后可能有意外收获"],"tips":["多喝水","适度运动"],"egg":{"type":"fortune","content":"今天会遇到一位老朋友"}}`,
			ValidFrom: "2026-01-01",
			ValidTo:   "2026-12-31",
		},
		{
			Kind:     KindDaily,
			Rarity:   RarityNormal,
			Title:    "工作锦囊",
			Tags:     "work,daily",
			Content:  `{"core":["上午处理重要事务","下午适合团队协作"],"tips":["检查邮件","整理桌面"],"egg":{"type":"work","content":"今天的工作效率会比平时高20%"}}`,
			ValidFrom: "2026-01-01",
			ValidTo:   "2026-12-31",
		},
		{
			Kind:     KindDaily,
			Rarity:   RarityRare,
			Title:    "财运锦囊",
			Tags:     "money,fortune",
			Content:  `{"core":["今日财运平平","避免大额支出"],"tips":["记账","预算规划"],"egg":{"type":"money","content":"可能会发现一笔被遗忘的零钱"}}`,
			ValidFrom: "2026-01-01",
			ValidTo:   "2026-12-31",
		},
		{
			Kind:     KindDaily,
			Rarity:   RarityNormal,
			Title:    "情感指南",
			Tags:     "relationship,daily",
			Content:  `{"core":["今天适合表达感谢","倾听比说话更重要"],"tips":["给父母发个消息","微笑面对陌生人"],"egg":{"type":"heart","content":"今天会收到一个温暖的问候"}}`,
			ValidFrom: "2026-01-01",
			ValidTo:   "2026-12-31",
		},
		{
			Kind:     KindDaily,
			Rarity:   RarityNormal,
			Title:    "健康提醒",
			Tags:     "health,daily",
			Content:  `{"core":["注意颈椎保护","眼睛需要休息"],"tips":["做眼保健操","站起来走走"],"egg":{"type":"health","content":"今天的步数会超过10000"}}`,
			ValidFrom: "2026-01-01",
			ValidTo:   "2026-12-31",
		},
		{
			Kind:     KindDaily,
			Rarity:   RarityRare,
			Title:    "学习灵感",
			Tags:     "study,daily",
			Content:  `{"core":["适合深度学习新技能","记忆力处于高峰"],"tips":["复习旧知识","尝试新工具"],"egg":{"type":"study","content":"今天会记住一个难记的知识点"}}`,
			ValidFrom: "2026-01-01",
			ValidTo:   "2026-12-31",
		},
		{
			Kind:     KindDaily,
			Rarity:   RarityLimited,
			Title:    "超级幸运日",
			Tags:     "lucky,special",
			Content:  `{"core":["今日运势爆棚","意外惊喜在等你"],"tips":["尝试新事物","相信自己的直觉"],"egg":{"type":"super","content":"今天会有双份好运降临"}}`,
			ValidFrom: "2026-01-01",
			ValidTo:   "2026-12-31",
			MaxUsage:  100, // Rarely appears
		},
		{
			Kind:     KindDaily,
			Rarity:   RarityNormal,
			Title:    "周末计划",
			Tags:     "weekend,plan",
			Content:  `{"core":["适合户外活动","约朋友聚聚"],"tips":["查天气预报","提前订餐厅"],"egg":{"type":"weekend","content":"今天的聚会会很愉快"}}`,
			ValidFrom: "2026-01-01",
			ValidTo:   "2026-12-31",
		},
		{
			Kind:     KindDaily,
			Rarity:   RarityNormal,
			Title:    "消费建议",
			Tags:     "shopping,money",
			Content:  `{"core":["理性消费","货比三家"],"tips":["列购物清单","避免冲动消费"],"egg":{"type":"shopping","content":"今天能买到性价比超高的商品"}}`,
			ValidFrom: "2026-01-01",
			ValidTo:   "2026-12-31",
		},
		{
			Kind:     KindDaily,
			Rarity:   RarityRare,
			Title:    "创意灵感",
			Tags:     "creative,idea",
			Content:  `{"core":["创意指数爆棚","适合头脑风暴"],"tips":["记录灵感","尝试不同角度思考"],"egg":{"type":"idea","content":"今天会想出三个好点子"}}`,
			ValidFrom: "2026-01-01",
			ValidTo:   "2026-12-31",
		},
	}

	for _, tpl := range templates {
		// Skip if exists with same title
		var existing model.PouchTemplate
		if err := g.db.WithContext(ctx).
			Where("kind = ? AND title = ?", tpl.Kind, tpl.Title).
			First(&existing).Error; err == nil {
			continue // already exists
		}
		if err := g.db.WithContext(ctx).Create(&tpl).Error; err != nil {
			g.log.Error("seed template failed", zap.String("title", tpl.Title), zap.Error(err))
		}
	}
	return nil
}

// fastRand returns a random int [0, max) using math/rand for non-crypto purposes.
func fastRand(max int) int {
	return int(time.Now().UnixNano() % int64(max))
}

// InvalidateTemplateCache clears the template cache.
func (g *DailyGenerator) InvalidateTemplateCache(ctx context.Context) {
	if g.rdb != nil {
		g.rdb.Del(ctx, "tpl:daily")
	}
}
