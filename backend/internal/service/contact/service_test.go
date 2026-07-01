package contact

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/jinang/mvp-backend/internal/event"
	"github.com/jinang/mvp-backend/internal/model"
)

func newTestService(t *testing.T) (*Service, *gorm.DB, *event.Bus) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.Contact{}, &model.Pouch{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	bus := event.New()
	svc := New(db, bus)
	RegisterPouchOnContactCreated(bus, db, zap.NewNop())
	return svc, db, bus
}

func TestCreateAndList(t *testing.T) {
	svc, _, _ := newTestService(t)
	ctx := context.Background()

	c, hint, err := svc.Create(ctx, 1, ContactInput{Name: "妈妈", Birthday: "1965-03-08", BirthdayType: "solar"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if c.ID == 0 || hint == "" {
		t.Fatalf("bad create: %+v hint=%q", c, hint)
	}
	items, err := svc.List(ctx, 1)
	if err != nil || len(items) != 1 {
		t.Fatalf("list: %v len=%d", err, len(items))
	}
}

func TestCreateRequiresName(t *testing.T) {
	svc, _, _ := newTestService(t)
	if _, _, err := svc.Create(ctxbg(), 1, ContactInput{}); err != ErrNameRequired {
		t.Fatalf("expected ErrNameRequired, got %v", err)
	}
}

func TestUpdatePartial(t *testing.T) {
	svc, _, _ := newTestService(t)
	ctx := ctxbg()
	c, _, _ := svc.Create(ctx, 1, ContactInput{Name: "爸爸", Birthday: "1970-01-01"})
	enabled := false
	updated, err := svc.Update(ctx, 1, c.ID, ContactInput{Relation: "父", NotifyEnabled: &enabled})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if updated.Relation != "父" || updated.NotifyEnabled != false {
		t.Fatalf("partial update failed: %+v", updated)
	}
	// Name must be unchanged (empty input field => no overwrite).
	if updated.Name != "爸爸" {
		t.Fatalf("name should be unchanged, got %q", updated.Name)
	}
}

func TestDeleteNotFound(t *testing.T) {
	svc, _, _ := newTestService(t)
	if err := svc.Delete(ctxbg(), 1, 999); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestImportDedupesAndUpdates(t *testing.T) {
	svc, _, _ := newTestService(t)
	ctx := ctxbg()

	// seed: 妈妈 with empty relation/tags
	c, _, _ := svc.Create(ctx, 1, ContactInput{Name: "妈妈", Birthday: "1965-03-08"})
	_ = c

	// import same (name+birthday) with richer fields + a new contact
	created, updated, err := svc.Import(ctx, 1, []ContactInput{
		{Name: "妈妈", Birthday: "1965-03-08", Relation: "母", Tags: "生日,礼物"},
		{Name: "妻子", Birthday: "1990-12-25"},
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if created != 1 || updated != 1 {
		t.Fatalf("expected created=1 updated=1, got created=%d updated=%d", created, updated)
	}

	got, _ := svc.Get(ctx, 1, 1)
	if got.Relation != "母" || got.Tags != "生日,礼物" {
		t.Fatalf("dedupe update did not fill empty fields: %+v", got)
	}
	items, _ := svc.List(ctx, 1)
	if len(items) != 2 {
		t.Fatalf("expected 2 contacts after import, got %d", len(items))
	}
}

func TestImportUniqueConstraintPreventsDup(t *testing.T) {
	svc, _, _ := newTestService(t)
	ctx := ctxbg()
	if _, _, err := svc.Create(ctx, 1, ContactInput{Name: "妈妈", Birthday: "1965-03-08"}); err != nil {
		t.Fatal(err)
	}
	// Direct duplicate Create (not via import) must hit the unique index.
	_, _, err := svc.Create(ctx, 1, ContactInput{Name: "妈妈", Birthday: "1965-03-08"})
	if err == nil {
		t.Fatal("expected unique constraint error on duplicate create")
	}
}

func TestLunarToSolarConversion(t *testing.T) {
	// 2024 lunar 二月初二 -> solar 2024-03-11 (known mapping)
	got, err := LunarToSolar("2024-02-02")
	if err != nil {
		t.Fatalf("lunar to solar: %v", err)
	}
	if got != "2024-03-11" {
		t.Fatalf("expected 2024-03-11, got %s", got)
	}
}

func TestSolarToLunarRoundTrip(t *testing.T) {
	solar := "2024-03-11"
	lunar, err := SolarToLunar(solar)
	if err != nil {
		t.Fatalf("solar to lunar: %v", err)
	}
	back, err := LunarToSolar(lunar)
	if err != nil {
		t.Fatalf("lunar to solar: %v", err)
	}
	if back != solar {
		t.Fatalf("round trip failed: %s -> %s -> %s", solar, lunar, back)
	}
}

func TestNormalizeBirthdayPassthrough(t *testing.T) {
	got, err := NormalizeBirthday("solar", "1965-03-08")
	if err != nil || got != "1965-03-08" {
		t.Fatalf("solar passthrough: got=%s err=%v", got, err)
	}
	got, err = NormalizeBirthday("", "")
	if err != nil || got != "" {
		t.Fatalf("empty passthrough: got=%q err=%v", got, err)
	}
}

func TestCreateTriggersPendingPouch(t *testing.T) {
	svc, db, _ := newTestService(t)
	ctx := ctxbg()
	c, _, err := svc.Create(ctx, 1, ContactInput{Name: "妈妈", Birthday: "1965-03-08"})
	if err != nil {
		t.Fatal(err)
	}
	var pouches []model.Pouch
	db.Find(&pouches, "user_id = ?", 1)
	if len(pouches) != 1 {
		t.Fatalf("expected 1 pending pouch, got %d", len(pouches))
	}
	p := pouches[0]
	if p.Kind != "node" || p.Status != "pending" || p.Title != "妈妈的生日锦囊" {
		t.Fatalf("bad pouch: %+v", p)
	}
	// source_id should reference the contact id
	if p.SourceID != idStr(c.ID) {
		t.Fatalf("source_id=%s want=%s", p.SourceID, idStr(c.ID))
	}
}

func TestNextBirthdayRollsToNextYear(t *testing.T) {
	now := time.Date(2026, 7, 1, 0, 0, 0, 0, time.Local)
	got, err := NextBirthday("1965-03-08", now)
	if err != nil {
		t.Fatal(err)
	}
	// 2026-03-08 is before 2026-07-01, so next is 2027-03-08
	if got != "2027-03-08" {
		t.Fatalf("expected 2027-03-08, got %s", got)
	}
	got2, _ := NextBirthday("1965-12-25", now)
	if got2 != "2026-12-25" {
		t.Fatalf("expected 2026-12-25, got %s", got2)
	}
}

func ctxbg() context.Context { return context.Background() }

func idStr(id uint) string { return strconv.FormatUint(uint64(id), 10) }
