package sessionmanagement_test

import (
	"slices"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/session"

	sm "github.com/jeffersongoncalves/laravel-go-session-management"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestListsRevokesAndPrunes(t *testing.T) {
	ctx := laraveltest.New(t, laravel.Options{
		Drivers:    []db.Driver{sqlite.Driver},
		Packages:   []laravel.Package{sm.New()},
		Migrations: []db.Migration{{Name: "2026_01_01_000000_create_sessions_table", Run: session.CreateTable}},
	}, laraveltest.Env(map[string]string{
		"DATABASE_URL":     "sqlite::memory:",
		"SESSION_LIFETIME": "120",
	}), laraveltest.RefreshDatabase).Context()

	now := time.Now()
	for _, row := range []struct {
		id   string
		user any
		at   time.Time
	}{
		{"a", int64(1), now},
		{"b", int64(1), now.Add(-time.Minute)},
		{"c", int64(2), now},
		{"d", nil, now},
		{"e", int64(1), now.Add(-3 * time.Hour)},
	} {
		if err := db.Table("sessions").Insert(ctx, db.Values{
			"id": row.id, "user_id": row.user, "ip_address": "127.0.0.1", "user_agent": "Firefox",
			"payload": "", "last_activity": row.at,
		}); err != nil {
			t.Fatal(err)
		}
	}

	mine := must(sm.ForUser(ctx, 1))
	ids := []string{}
	for _, s := range mine {
		ids = append(ids, s.ID)
	}
	if !slices.Equal(ids, []string{"a", "b"}) {
		t.Fatalf("ForUser = %v: active only, most recent first", ids)
	}
	if !mine[0].IsCurrent("a") || mine[0].IsExpired(ctx) || mine[0].UserAgent == nil || *mine[0].UserAgent != "Firefox" {
		t.Errorf("session = %+v", mine[0])
	}
	if n := len(must(sm.Active(ctx, false))); n != 3 {
		t.Errorf("active users = %d", n)
	}
	if n := len(must(sm.Active(ctx, true))); n != 4 {
		t.Errorf("active with the guest = %d", n)
	}

	if n := must(sm.RevokeUser(ctx, 1, "a")); n != 2 {
		t.Errorf("RevokeUser = %d, want b and the expired e", n)
	}
	if n := len(must(sm.ForUser(ctx, 1))); n != 1 {
		t.Errorf("left = %d", n)
	}
	if n := must(sm.Revoke(ctx, "c")); n != 1 {
		t.Errorf("Revoke = %d", n)
	}
	if n := must(sm.Revoke(ctx)); n != 0 {
		t.Errorf("Revoke() = %d", n)
	}
	if n := must(sm.Prune(ctx)); n != 0 {
		t.Errorf("Prune = %d: nothing expired left", n)
	}
}
