package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/jinang/mvp-backend/internal/config"
	"github.com/jinang/mvp-backend/internal/event"
	"github.com/jinang/mvp-backend/internal/handler"
	"github.com/jinang/mvp-backend/internal/middleware"
	"github.com/jinang/mvp-backend/internal/router"
	"github.com/jinang/mvp-backend/internal/service/auth"
	"github.com/jinang/mvp-backend/internal/service/contact"
	"github.com/jinang/mvp-backend/internal/service/content"
	eventsvc "github.com/jinang/mvp-backend/internal/service/event"
	"github.com/jinang/mvp-backend/internal/service/node"
	"github.com/jinang/mvp-backend/internal/service/pouch"
	"github.com/jinang/mvp-backend/internal/service/share"
	"github.com/jinang/mvp-backend/internal/service/user"
	"github.com/jinang/mvp-backend/internal/store"
	"github.com/jinang/mvp-backend/pkg/logger"
)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		panic("load config: " + err.Error())
	}

	log, err := logger.New(cfg.App.Env)
	if err != nil {
		panic("init logger: " + err.Error())
	}
	defer log.Sync()

	db, err := store.NewMySQL(cfg.MySQL)
	if err != nil {
		log.Fatal("connect mysql", zap.Error(err))
	}
	rdb := store.NewRedis(cfg.Redis)

	// Account subsystem.
	jwtSvc := auth.NewJWTService(cfg.App)
	wxMP := auth.NewWeChatMPClient(cfg.Wechat)
	wxH5 := auth.NewWeChatH5Client(cfg.Wechat)
	smsProvider := auth.NewSMSProvider(cfg.SMS)
	smsCode := auth.NewSMSCodeService(rdb, smsProvider, cfg.SMS)
	authSvc := auth.New(db, rdb, jwtSvc, wxMP, wxH5, smsCode, cfg, log)

	// In-process event bus + contact subsystem (creates pending birthday pouches).
	bus := event.New()
	contactSvc := contact.New(db, bus)
	contact.RegisterPouchOnContactCreated(bus, db, log)

	// Calendar node subsystem.
	nodeSvc := node.New(db, bus)
	handler.NewNodePouchSubscriber(db, &handler.ZapLoggerAdapter{Logger: log}).Register(bus)

	// Pouch subsystem.
	pouchSvc := pouch.NewService(db, rdb)
	dailyGen := pouch.NewDailyGenerator(db, rdb, log)
	specialGen := pouch.NewSpecialGenerator(db, rdb, log)

	// Share subsystem (for invite/referral).
	shareSvc := share.NewService(db, rdb, bus)

	// User center subsystem.
	userSvc := user.NewService(db)
	userHistorySvc := user.NewPouchHistoryService(db)
	exportWorker := user.NewExportWorker(db, log)

	// Content moderation subsystem.
	contentSvc := content.NewService(log)

	// Event tracking subsystem.
	eventSvc := eventsvc.NewService(db, log)

	gin.SetMode(cfg.App.GinMode())
	engine := gin.New()
	engine.Use(
		middleware.Recovery(log),
		middleware.RequestID(),
		middleware.CORS(),
		middleware.AccessLog(log),
	)

	deps := &handler.Deps{DB: db, RDB: rdb, Cfg: cfg, Log: log, AuthSvc: authSvc, JWT: jwtSvc, Contact: contactSvc, Content: contentSvc, Event: eventSvc, Node: nodeSvc, Pouch: pouchSvc, Special: specialGen, Share: shareSvc, User: userSvc, UserHistory: userHistorySvc, ExportWorker: exportWorker}
	router.Register(engine, deps)

	// Internal cron endpoints (protected by simple auth or internal network).
	cronHandler := handler.NewDailyCronHandler(dailyGen)
	cronGroup := engine.Group("/_internal")
	cronHandler.RegisterCron(cronGroup)

	srv := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: engine,
	}

	go func() {
		log.Info("server listening on " + cfg.App.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("listen", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("server forced shutdown", zap.Error(err))
	}
	log.Info("server exited")
}
