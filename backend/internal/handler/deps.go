package handler

import (
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/config"
	"github.com/jinang/mvp-backend/internal/service/auth"
	"github.com/jinang/mvp-backend/internal/service/contact"
	"github.com/jinang/mvp-backend/internal/service/content"
	"github.com/jinang/mvp-backend/internal/service/event"
	"github.com/jinang/mvp-backend/internal/service/node"
	"github.com/jinang/mvp-backend/internal/service/pouch"
	"github.com/jinang/mvp-backend/internal/service/share"
	"github.com/jinang/mvp-backend/internal/service/user"
)

// Deps bundles the shared dependencies passed to every handler.
type Deps struct {
	DB           *gorm.DB
	RDB          *redis.Client
	Cfg          *config.Config
	Log          *zap.Logger
	AuthSvc      auth.AuthService
	JWT          auth.JWTService
	Contact      *contact.Service
	Content      *content.Service
	Event        *event.Service
	Node         *node.Service
	Pouch        *pouch.Service
	Special      *pouch.SpecialGenerator
	Share        *share.Service
	User         *user.Service
	UserHistory  *user.PouchHistoryService
	ExportWorker *user.ExportWorker
}
