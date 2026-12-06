package repository

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	_ "github.com/lib/pq"
)

// TEST_CHECKIN_DSN points to a disposable test database, never the live database.
func checkinTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("TEST_CHECKIN_DSN")
	if dsn == "" {
		t.Skip("TEST_CHECKIN_DSN is not set")
	}
	root, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("checkin_test_%d", time.Now().UnixNano())
	if _, err = root.Exec(`CREATE SCHEMA ` + schema); err != nil {
		root.Close()
		t.Fatal(err)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := sql.Open("postgres", u.String())
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(20)
	t.Cleanup(func() { db.Close(); root.Exec(`DROP SCHEMA ` + schema + ` CASCADE`); root.Close() })
	_, err = db.Exec(`CREATE TABLE users(id BIGINT PRIMARY KEY,balance NUMERIC(20,8) NOT NULL,concurrency INTEGER NOT NULL DEFAULT 1,status TEXT DEFAULT 'active',deleted_at TIMESTAMPTZ,updated_at TIMESTAMPTZ DEFAULT NOW()); INSERT INTO users(id,balance) VALUES(1,10),(2,0),(3,5),(4,5);`)
	if err != nil {
		t.Fatal(err)
	}
	migration, err := os.ReadFile("../../migrations/253_daily_checkin.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(string(migration)); err != nil {
		t.Fatal(err)
	}
	return db
}
func TestCheckinConcurrentModesCreditOnce(t *testing.T) {
	db := checkinTestDB(t)
	repo := NewCheckinRepository(db)
	ctx := context.Background()
	var successes atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			mode := "normal"
			if i%2 == 1 {
				mode = "luck"
			}
			_, err := repo.Claim(ctx, 1, "2026-12-07", mode, service.CheckinRequest{BetAmount: 1}, func(_, max float64) (float64, error) { return max, nil })
			if err == nil {
				successes.Add(1)
			} else if err != service.ErrCheckinDuplicate {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatalf("got %d successful claims", successes.Load())
	}
	var count int
	var balance, expected float64
	if err := db.QueryRow(`SELECT balance,10+(SELECT SUM(reward_amount) FROM user_checkins WHERE user_id=1),(SELECT COUNT(*) FROM user_checkins WHERE user_id=1) FROM users WHERE id=1`).Scan(&balance, &expected, &count); err != nil {
		t.Fatal(err)
	}
	if count != 1 || balance != expected {
		t.Fatalf("balance=%v expected=%v records=%d", balance, expected, count)
	}
}
func TestCheckinValidationRollbackAndStreak(t *testing.T) {
	db := checkinTestDB(t)
	repo := NewCheckinRepository(db)
	ctx := context.Background()
	draw := func(min, max float64) (float64, error) { return min, nil }
	if _, err := repo.Claim(ctx, 2, "2026-12-07", "luck", service.CheckinRequest{BetAmount: 1}, draw); err != service.ErrCheckinBet {
		t.Fatal(err)
	}
	if _, err := repo.Claim(ctx, 2, "2026-12-07", "normal", service.CheckinRequest{}, draw); err != nil {
		t.Fatalf("invalid stake consumed claim: %v", err)
	}
	if _, err := repo.Claim(ctx, 3, "2026-12-07", "normal", service.CheckinRequest{}, func(_, _ float64) (float64, error) { return 0, fmt.Errorf("entropy failure") }); err == nil {
		t.Fatal("expected rollback")
	}
	r, err := repo.Claim(ctx, 3, "2026-12-07", "luck", service.CheckinRequest{BetAmount: 1}, draw)
	if err != nil {
		t.Fatal(err)
	}
	if r.RewardAmount != -.9 || r.BalanceAfter != 4.1 {
		t.Fatalf("incorrect loss: %+v", r)
	}
	r, err = repo.Claim(ctx, 3, "2026-12-08", "normal", service.CheckinRequest{}, draw)
	if err != nil || r.StreakDays != 2 {
		t.Fatalf("streak: %+v %v", r, err)
	}
	s, err := repo.Status(ctx, 3, "2026-12-09")
	if err != nil || s.StreakDays != 2 || !s.CanCheckin {
		t.Fatalf("yesterday streak: %+v %v", s, err)
	}
	s, err = repo.Status(ctx, 3, "2026-12-10")
	if err != nil || s.StreakDays != 0 {
		t.Fatalf("broken streak: %+v %v", s, err)
	}
	c, err := repo.Config(ctx)
	if err != nil {
		t.Fatal(err)
	}
	c.Enabled = false
	c.LuckEnabled = false
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Claim(ctx, 4, "2026-12-07", "normal", service.CheckinRequest{}, draw); err != service.ErrCheckinDisabled {
		t.Fatal(err)
	}
}
