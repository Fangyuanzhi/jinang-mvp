package pouch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jinang/mvp-backend/internal/model"
)

// Scene definitions with parameter schemas.
type Scene struct {
	Key         string           `json:"key"`
	Label       string           `json:"label"`
	Description string           `json:"description"`
	Params      []ParamDef       `json:"params"`
}

// ParamDef defines a scene parameter.
type ParamDef struct {
	Key      string   `json:"key"`
	Label    string   `json:"label"`
	Type     string   `json:"type"` // string, number, enum, array
	Required bool     `json:"required"`
	Options  []string `json:"options,omitempty"`
	Min      *int     `json:"min,omitempty"`
	Max      *int     `json:"max,omitempty"`
}

// SceneParams holds the validated parameters for generation.
type SceneParams struct {
	Scene  string                 `json:"scene"`
	Params map[string]interface{} `json:"params"`
}

// AIProvider is the interface for AI content generation.
type AIProvider interface {
	Polish(ctx context.Context, content *Content, timeout time.Duration) (*Content, error)
}

// NoopAIProvider is a no-op AI provider (for MVP).
type NoopAIProvider struct{}

// Polish returns the original content without modification.
func (n *NoopAIProvider) Polish(ctx context.Context, content *Content, timeout time.Duration) (*Content, error) {
	return content, nil
}

// SpecialGenerator handles special pouch generation.
type SpecialGenerator struct {
	db         *gorm.DB
	rdb        *redis.Client
	log        *zap.Logger
	aiProvider AIProvider
}

// NewSpecialGenerator creates a special generator.
func NewSpecialGenerator(db *gorm.DB, rdb *redis.Client, log *zap.Logger) *SpecialGenerator {
	return &SpecialGenerator{
		db:         db,
		rdb:        rdb,
		log:        log,
		aiProvider: &NoopAIProvider{}, // MVP: no AI
	}
}

// SetAIProvider allows injecting a real AI provider.
func (g *SpecialGenerator) SetAIProvider(p AIProvider) {
	g.aiProvider = p
}

// GetScenes returns all available scenes with their parameter schemas.
func (g *SpecialGenerator) GetScenes() []Scene {
	return []Scene{
		{
			Key:         "gift",
			Label:       "送礼",
			Description: "为特定场合挑选合适的礼物",
			Params: []ParamDef{
				{Key: "budget_min", Label: "预算下限", Type: "number", Required: true, Min: intPtr(0)},
				{Key: "budget_max", Label: "预算上限", Type: "number", Required: true, Min: intPtr(0)},
				{Key: "recipient_relation", Label: "收礼人关系", Type: "enum", Required: true,
					Options: []string{"parent", "partner", "child", "friend", "colleague", "other"}},
				{Key: "occasion", Label: "场合", Type: "enum", Required: true,
					Options: []string{"birthday", "mid_autumn", "spring_festival", "anniversary", "graduation", "other"}},
				{Key: "preferences", Label: "偏好标签", Type: "array", Required: false,
					Options: []string{"health", "food", "tech", "art", "sport", "reading", "travel"}},
			},
		},
		{
			Key:         "travel",
			Label:       "出行",
			Description: "旅行规划和必备清单",
			Params: []ParamDef{
				{Key: "destination", Label: "目的地", Type: "string", Required: true},
				{Key: "days", Label: "天数", Type: "number", Required: true, Min: intPtr(1), Max: intPtr(30)},
				{Key: "travelers", Label: "出行人数", Type: "number", Required: true, Min: intPtr(1)},
				{Key: "purpose", Label: "出行目的", Type: "enum", Required: true,
					Options: []string{"leisure", "business", "family", "adventure"}},
				{Key: "season", Label: "季节", Type: "enum", Required: false,
					Options: []string{"spring", "summer", "autumn", "winter"}},
			},
		},
		{
			Key:         "shopping",
			Label:       "凑单",
			Description: "凑单满减最优方案",
			Params: []ParamDef{
				{Key: "target_amount", Label: "目标金额", Type: "number", Required: true},
				{Key: "current_amount", Label: "当前金额", Type: "number", Required: true},
				{Key: "platform", Label: "平台", Type: "enum", Required: false,
					Options: []string{"taobao", "jd", "pdd", "other"}},
				{Key: "categories", Label: "商品类别", Type: "array", Required: false,
					Options: []string{"daily", "food", "beauty", "home", "digital"}},
			},
		},
		{
			Key:         "exam",
			Label:       "备考",
			Description: "考试复习计划和技巧",
			Params: []ParamDef{
				{Key: "exam_type", Label: "考试类型", Type: "enum", Required: true,
					Options: []string{"school", "cert", "language", "civil", "other"}},
				{Key: "days_until", Label: "剩余天数", Type: "number", Required: true, Min: intPtr(1), Max: intPtr(365)},
				{Key: "subject", Label: "科目/主题", Type: "string", Required: false},
				{Key: "level", Label: "当前水平", Type: "enum", Required: false,
					Options: []string{"beginner", "intermediate", "advanced"}},
			},
		},
		{
			Key:         "business",
			Label:       "出差",
			Description: "商务出差准备和行程管理",
			Params: []ParamDef{
				{Key: "destination", Label: "目的地", Type: "string", Required: true},
				{Key: "days", Label: "天数", Type: "number", Required: true, Min: intPtr(1)},
				{Key: "meeting_type", Label: "会议类型", Type: "enum", Required: false,
					Options: []string{"internal", "client", "conference", "training"}},
				{Key: "preparation", Label: "需要准备", Type: "array", Required: false,
					Options: []string{"docs", "samples", "equip", "gifts"}},
			},
		},
	}
}

// ValidateParams validates scene parameters against schema.
func (g *SpecialGenerator) ValidateParams(sceneKey string, params map[string]interface{}) error {
	scenes := g.GetScenes()
	var scene *Scene
	for i := range scenes {
		if scenes[i].Key == sceneKey {
			scene = &scenes[i]
			break
		}
	}
	if scene == nil {
		return errors.New("invalid scene")
	}

	for _, def := range scene.Params {
		val, ok := params[def.Key]
		if def.Required && !ok {
			return fmt.Errorf("missing required param: %s", def.Key)
		}
		if !ok {
			continue
		}

		// Type validation
		switch def.Type {
		case "number":
			n, ok := val.(float64)
			if !ok {
				return fmt.Errorf("param %s must be number", def.Key)
			}
			if def.Min != nil && int(n) < *def.Min {
				return fmt.Errorf("param %s must be >= %d", def.Key, *def.Min)
			}
			if def.Max != nil && int(n) > *def.Max {
				return fmt.Errorf("param %s must be <= %d", def.Key, *def.Max)
			}
		case "enum":
			s, ok := val.(string)
			if !ok {
				return fmt.Errorf("param %s must be string", def.Key)
			}
			found := false
			for _, opt := range def.Options {
				if opt == s {
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("param %s invalid value", def.Key)
			}
		}
	}

	return nil
}

// Generate creates a special pouch for a user, consuming quota.
func (g *SpecialGenerator) Generate(ctx context.Context, uid uint, params SceneParams) (*model.Pouch, error) {
	// Validate params
	if err := g.ValidateParams(params.Scene, params.Params); err != nil {
		return nil, fmt.Errorf("invalid params: %w", err)
	}

	var pouch model.Pouch
	err := g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Check and consume quota with row lock
		var user model.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("id = ?", uid).
			First(&user).Error; err != nil {
			return fmt.Errorf("fetch user: %w", err)
		}
		if user.FreeQuota <= 0 {
			return ErrNoQuota
		}

		// Consume quota
		if err := tx.Model(&model.User{}).
			Where("id = ? AND free_quota > 0", uid).
			Update("free_quota", gorm.Expr("free_quota - 1")).Error; err != nil {
			return fmt.Errorf("consume quota: %w", err)
		}

		// 2. Select template based on scene and params
		tpl, err := g.selectTemplate(tx, params)
		if err != nil {
			return fmt.Errorf("select template: %w", err)
		}

		// 3. Build content
		content := g.buildContent(tpl, params)

		// 4. (Optional) AI polish with timeout
		polished, err := g.tryPolish(ctx, content)
		if err == nil {
			content = polished
		}

		contentJSON, _ := json.Marshal(content)

		// 5. Create pouch
		pouch = model.Pouch{
			UserID:   uid,
			Kind:     KindSpecial,
			Rarity:   tpl.Rarity,
			SourceID: fmt.Sprintf("tpl:%d", tpl.ID),
			Title:    g.generateTitle(params, tpl),
			Content:  string(contentJSON),
			Status:   StatusPending,
		}
		if err := tx.Create(&pouch).Error; err != nil {
			return fmt.Errorf("create pouch: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &pouch, nil
}

// tryPolish attempts AI polish with 3 second timeout.
func (g *SpecialGenerator) tryPolish(ctx context.Context, content *Content) (*Content, error) {
	if g.aiProvider == nil {
		return nil, errors.New("no AI provider")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return g.aiProvider.Polish(ctx, content, 3*time.Second)
}

// selectTemplate picks a template based on scene and budget.
func (g *SpecialGenerator) selectTemplate(tx *gorm.DB, params SceneParams) (*model.PouchTemplate, error) {
	var tpls []model.PouchTemplate
	if err := tx.Where("kind = ? AND tags LIKE ?", KindSpecial, fmt.Sprintf("%%%s%%", params.Scene)).
		Where("max_usage = 0 OR usage_count < max_usage").
		Find(&tpls).Error; err != nil {
		return nil, err
	}
	if len(tpls) == 0 {
		return nil, errors.New("no template available for this scene")
	}

	// Budget filtering if applicable
	if budgetMax, ok := params.Params["budget_max"].(float64); ok {
		var filtered []model.PouchTemplate
		for _, t := range tpls {
			// Parse template content to check suggested price range
			// For MVP, simplified: accept all
			_ = budgetMax
			filtered = append(filtered, t)
		}
		if len(filtered) > 0 {
			tpls = filtered
		}
	}

	// Random selection
	idx := fastRandInt(len(tpls))
	return &tpls[idx], nil
}

// buildContent assembles content from template and params.
func (g *SpecialGenerator) buildContent(tpl *model.PouchTemplate, params SceneParams) *Content {
	var content Content
	json.Unmarshal([]byte(tpl.Content), &content)

	// Add disclaimer to egg
	if content.Egg == nil {
		content.Egg = &Egg{}
	}
	content.Egg.Type = "disclaimer"
	content.Egg.Content = "本锦囊内容仅供参考，不构成任何购买建议。请根据个人实际情况谨慎决策。"

	return &content
}

// generateTitle creates a personalized title.
func (g *SpecialGenerator) generateTitle(params SceneParams, tpl *model.PouchTemplate) string {
	scenes := g.GetScenes()
	var sceneLabel string
	for _, s := range scenes {
		if s.Key == params.Scene {
			sceneLabel = s.Label
			break
		}
	}
	return fmt.Sprintf("%s锦囊：%s", sceneLabel, tpl.Title)
}

// GetQuota returns user's remaining quota.
func (g *SpecialGenerator) GetQuota(ctx context.Context, uid uint) (int, error) {
	var user model.User
	if err := g.db.WithContext(ctx).Select("free_quota").Where("id = ?", uid).First(&user).Error; err != nil {
		return 0, err
	}
	return user.FreeQuota, nil
}

// RewardQuota adds quota to user (for ad watch, share, invite).
func (g *SpecialGenerator) RewardQuota(ctx context.Context, uid uint, amount int, reason string) error {
	return g.db.WithContext(ctx).Model(&model.User{}).
		Where("id = ?", uid).
		Update("free_quota", gorm.Expr("free_quota + ?", amount)).Error
}

// SeedSpecialTemplates inserts initial special pouch templates.
func (g *SpecialGenerator) SeedSpecialTemplates(ctx context.Context) error {
	templates := []model.PouchTemplate{
		// Gift scene templates
		{
			Kind:    KindSpecial,
			Rarity:  RarityNormal,
			Title:   "实用健康礼",
			Tags:    "gift,parent,health",
			Content: `{"core":["按摩仪 - 缓解肩颈疲劳","有机茶叶 - 养生首选","血压计 - 日常监测"],"tips":["注意礼品包装","附上手写卡片"],"egg":{"type":"health","content":"实用礼物最贴心"}}`,
		},
		{
			Kind:    KindSpecial,
			Rarity:  RarityRare,
			Title:   "浪漫情侣礼",
			Tags:    "gift,partner,romance",
			Content: `{"core":["定制首饰 - 刻上纪念日","香薰套装 - 营造氛围","手写情书 - 心意无价"],"tips":["提前准备惊喜","选择有意义的时间送出"],"egg":{"type":"romance","content":"真心比价格更重要"}}`,
		},
		// Travel scene templates
		{
			Kind:    KindSpecial,
			Rarity:  RarityNormal,
			Title:   "周末短途游",
			Tags:    "travel,leisure,short",
			Content: `{"core":["行程规划：景点+美食","住宿选择：交通便利","必带物品：身份证+充电宝"],"tips":["提前订房","查天气预报"],"egg":{"type":"travel","content":"说走就走的勇气+周全的准备"}}`,
		},
		{
			Kind:    KindSpecial,
			Rarity:  RarityRare,
			Title:   "商务出差清单",
			Tags:    "travel,business,efficiency",
			Content: `{"core":["证件：身份证+名片+行程单","设备：笔记本+充电器+转接头","资料：合同+样品+宣传册"],"tips":["提前2小时到机场","备份重要文件"],"egg":{"type":"business","content":"专业形象从准备开始"}}`,
		},
		// Shopping scene templates
		{
			Kind:    KindSpecial,
			Rarity:  RarityNormal,
			Title:   "凑单满减攻略",
			Tags:    "shopping,deal,save",
			Content: `{"core":["先买必需品凑基数","再加消耗品（纸巾/洗护）","最后用小件（文具/零食）精准凑"],"tips":["计算单价是否真划算","避免为了凑单买不需要的东西"],"egg":{"type":"money","content":"省钱是门技术活"}}`,
		},
		// Exam scene templates
		{
			Kind:    KindSpecial,
			Rarity:  RarityRare,
			Title:   "30天备考冲刺",
			Tags:    "exam,study,plan",
			Content: `{"core":["Week 1-2：基础知识过一遍","Week 3：真题演练+错题整理","Week 4：模拟测试+查漏补缺"],"tips":["每天固定时段学习","番茄工作法提升效率"],"egg":{"type":"study","content":"坚持比天赋更重要"}}`,
		},
		// Business trip templates
		{
			Kind:    KindSpecial,
			Rarity:  RarityNormal,
			Title:   "3天出差准备",
			Tags:    "business,short,prepare",
			Content: `{"core":["Day 1：会议+客户拜访","Day 2：现场考察+内部讨论","Day 3：总结+返程"],"tips":["提前联系当地同事","预留缓冲时间应对突发"],"egg":{"type":"business","content":"好的准备是成功的一半"}}`,
		},
	}

	for _, tpl := range templates {
		var existing model.PouchTemplate
		if err := g.db.WithContext(ctx).
			Where("kind = ? AND title = ?", tpl.Kind, tpl.Title).
			First(&existing).Error; err == nil {
			continue // exists
		}
		if err := g.db.WithContext(ctx).Create(&tpl).Error; err != nil {
			g.log.Error("seed special template failed", zap.String("title", tpl.Title), zap.Error(err))
		}
	}
	return nil
}

// Special errors.
var (
	ErrNoQuota    = errors.New("insufficient quota")
	ErrInvalidScene = errors.New("invalid scene")
)

func intPtr(n int) *int {
	return &n
}

func fastRandInt(max int) int {
	if max <= 0 {
		return 0
	}
	return int(time.Now().UnixNano() % int64(max))
}
