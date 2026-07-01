package node

import (
	"context"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/event"
	"github.com/jinang/mvp-backend/internal/model"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&model.User{}, &model.CalendarNode{}, &model.Pouch{})
	require.NoError(t, err)
	return db
}

func TestCreate_Validation(t *testing.T) {
	db := setupTestDB(t)
	svc := New(db, nil)
	ctx := context.Background()

	_, err := svc.Create(ctx, 1, NodeInput{Type: "travel", Title: "", NodeDate: "2026-10-01"})
	assert.ErrorIs(t, err, ErrTitleEmpty)

	_, err = svc.Create(ctx, 1, NodeInput{Type: "travel", Title: "T", NodeDate: ""})
	assert.ErrorIs(t, err, ErrDateEmpty)

	_, err = svc.Create(ctx, 1, NodeInput{Type: "invalid", Title: "T", NodeDate: "2026-10-01"})
	assert.ErrorIs(t, err, ErrInvalidType)
}

func TestCreate_Success(t *testing.T) {
	db := setupTestDB(t)
	bus := event.New()
	svc := New(db, bus)
	ctx := context.Background()

	n, err := svc.Create(ctx, 1, NodeInput{Type: "travel", Title: "国庆出行", NodeDate: "2026-10-01", LeadDays: 14})
	require.NoError(t, err)
	assert.Equal(t, "travel", n.Type)
	assert.Equal(t, "国庆出行", n.Title)
	assert.Equal(t, "2026-10-01", n.NodeDate)
	assert.Equal(t, 14, n.LeadDays)
	assert.Equal(t, uint(1), n.UserID)
}

func TestUpdate_NotFound(t *testing.T) {
	db := setupTestDB(t)
	svc := New(db, nil)
	ctx := context.Background()

	_, err := svc.Update(ctx, 1, 9999, NodeInput{Title: "X"})
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestDelete_NotFound(t *testing.T) {
	db := setupTestDB(t)
	svc := New(db, nil)
	ctx := context.Background()

	err := svc.Delete(ctx, 1, 9999)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestGet_SystemNodeVisible(t *testing.T) {
	db := setupTestDB(t)
	svc := New(db, nil)
	ctx := context.Background()

	// Insert system node
	sys := model.CalendarNode{UserID: 0, Type: "holiday", Title: "元旦", NodeDate: "2026-01-01"}
	require.NoError(t, db.Create(&sys).Error)

	n, err := svc.Get(ctx, 99, sys.ID)
	require.NoError(t, err)
	assert.Equal(t, uint(0), n.UserID)
}

func TestGet_UserNodeScoped(t *testing.T) {
	db := setupTestDB(t)
	svc := New(db, nil)
	ctx := context.Background()

	// Insert user node
	userNode := model.CalendarNode{UserID: 1, Type: "travel", Title: "出行", NodeDate: "2026-08-01"}
	require.NoError(t, db.Create(&userNode).Error)

	// Same user can see
	_, err := svc.Get(ctx, 1, userNode.ID)
	require.NoError(t, err)

	// Different user cannot see (system nodes can; user nodes cannot)
	_, err = svc.Get(ctx, 2, userNode.ID)
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestListByRange_MixedVisibility(t *testing.T) {
	db := setupTestDB(t)
	svc := New(db, nil)
	ctx := context.Background()

	// System node
	require.NoError(t, db.Create(&model.CalendarNode{UserID: 0, Type: "holiday", Title: "国庆", NodeDate: "2026-10-01"}).Error)
	// User 1 node
	require.NoError(t, db.Create(&model.CalendarNode{UserID: 1, Type: "travel", Title: "出行", NodeDate: "2026-10-02"}).Error)
	// User 2 node (should not appear for user 1)
	require.NoError(t, db.Create(&model.CalendarNode{UserID: 2, Type: "exam", Title: "考试", NodeDate: "2026-10-03"}).Error)

	nodes, err := svc.ListByRange(ctx, 1, "2026-10-01", "2026-10-03", "")
	require.NoError(t, err)
	assert.Len(t, nodes, 2) // system + own
	titles := []string{nodes[0].Title, nodes[1].Title}
	assert.Contains(t, titles, "国庆")
	assert.Contains(t, titles, "出行")
}

func TestListByRange_TypeFilter(t *testing.T) {
	db := setupTestDB(t)
	svc := New(db, nil)
	ctx := context.Background()

	require.NoError(t, db.Create(&model.CalendarNode{UserID: 0, Type: "holiday", Title: "元旦", NodeDate: "2026-01-01"}).Error)
	require.NoError(t, db.Create(&model.CalendarNode{UserID: 0, Type: "solar_term", Title: "小寒", NodeDate: "2026-01-05"}).Error)
	require.NoError(t, db.Create(&model.CalendarNode{UserID: 1, Type: "travel", Title: "出差", NodeDate: "2026-01-10"}).Error)

	nodes, err := svc.ListByRange(ctx, 1, "2026-01-01", "2026-01-31", "holiday")
	require.NoError(t, err)
	assert.Len(t, nodes, 1)
	assert.Equal(t, "元旦", nodes[0].Title)
}

func TestSeedSystemNodes_Idempotent(t *testing.T) {
	db := setupTestDB(t)
	svc := New(db, nil)
	ctx := context.Background()

	err := svc.SeedSystemNodes(ctx, 2026)
	require.NoError(t, err)

	var count1 int64
	db.Model(&model.CalendarNode{}).Where("user_id = 0").Count(&count1)
	require.Greater(t, count1, int64(0))

	// Run again should not duplicate
	err = svc.SeedSystemNodes(ctx, 2026)
	require.NoError(t, err)

	var count2 int64
	db.Model(&model.CalendarNode{}).Where("user_id = 0").Count(&count2)
	assert.Equal(t, count1, count2)
}

func TestParseDateRange_Month(t *testing.T) {
	ref := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	start, end := ParseDateRange("month", ref)
	assert.Equal(t, "2026-03-01", start)
	assert.Equal(t, "2026-03-31", end)
}

func TestParseDateRange_Week(t *testing.T) {
	// March 15 2026 is Sunday (Weekday 0)
	ref := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	start, end := ParseDateRange("week", ref)
	assert.Equal(t, "2026-03-09", start) // Monday
	assert.Equal(t, "2026-03-15", end)   // Sunday
}

func TestEvent_Emit(t *testing.T) {
	db := setupTestDB(t)
	bus := event.New()
	svc := New(db, bus)
	ctx := context.Background()

	received := make(chan string, 1)
	bus.Subscribe(TopicCreated, func(e event.Event) {
		n := e.Payload.(*model.CalendarNode)
		received <- n.Title
	})

	_, err := svc.Create(ctx, 1, NodeInput{Type: "travel", Title: "旅行", NodeDate: "2026-10-01"})
	require.NoError(t, err)

	select {
	case title := <-received:
		assert.Equal(t, "旅行", title)
	case <-time.After(time.Second):
		t.Fatal("event not received")
	}
}
