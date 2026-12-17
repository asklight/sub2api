package repository

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
)

func slotTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db := checkinTestDB(t)
	if _, e := db.Exec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS email TEXT NOT NULL DEFAULT '', ADD COLUMN IF NOT EXISTS username TEXT NOT NULL DEFAULT ''`); e != nil {
		t.Fatal(e)
	}
	if _, e := db.Exec(`UPDATE users SET username = 'user' || id, email = 'user' || id || '@example.com'`); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile("../../migrations/254_slot_machine.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(string(data)); e != nil {
		t.Fatal(e)
	}
	return db
}
func slotFixed(n int) func(int) (int, error) { return func(int) (int, error) { return n, nil } }
func slotNow() time.Time                     { return time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC) }
func slotCheckBalance(t *testing.T, db *sql.DB, uid int64, want float64) {
	t.Helper()
	var got float64
	if e := db.QueryRow(`SELECT balance FROM users WHERE id=$1`, uid).Scan(&got); e != nil {
		t.Fatal(e)
	}
	if got != want {
		t.Fatalf("balance got %v want %v", got, want)
	}
}

func TestSlotBalanceRuleStatusAndSpin(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx, now := context.Background(), slotNow()
	if _, err := repo.Config(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE slot_settings SET config=config-'high_balance_enabled'-'high_balance_threshold' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	c, err := repo.Config(ctx)
	if err != nil || c.HighBalanceEnabled || c.HighBalanceThreshold != 200 {
		t.Fatalf("legacy settings: %+v %v", c, err)
	}
	base, high := 100, 750
	c.HighBalanceEnabled = true
	c.HighBalanceThreshold = 9.99
	c.Tiers[1].HighBalanceBombProbability = &high
	if err := repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	s, err := repo.Status(ctx, 1, now)
	if err != nil || s.HighBalanceThreshold != 9.99 || s.Tiers[1].BaseBombProbability != base || s.Tiers[1].BombProbability() != high || s.Tiers[2].BombProbability() != base {
		t.Fatalf("unexpected odds: %+v %v", s, err)
	}
	req := service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString(), ExpectedBombProbability: &base}
	noDraw := func(int) (int, error) { t.Fatal("unexpected draw"); return 0, nil }
	if _, err = repo.Spin(ctx, 1, req, now, noDraw); err != service.ErrSlotOddsChanged {
		t.Fatalf("stale pool accepted: %v", err)
	}
	slotCheckBalance(t, db, 1, 10)
	req.ExpectedBombProbability = &high
	v, err := repo.Spin(ctx, 1, req, now, slotFixed(9300))
	if err != nil || v.Outcome != "bomb" || v.Bomb != .15 {
		t.Fatalf("pre-fee pool or post-fee penalty: %+v %v", v, err)
	}
	retry, err := repo.Spin(ctx, 1, req, now, noDraw)
	if err != nil || retry.ID != v.ID {
		t.Fatalf("retry did not return original round: %+v %v", retry, err)
	}
	slotCheckBalance(t, db, 1, 4.85)
	s, err = repo.Status(ctx, 1, now)
	if err != nil || s.Tiers[1].BombProbability() != base || s.Tiers[1].Remaining != 4 {
		t.Fatalf("odds after crossing below threshold: %+v %v", s, err)
	}
}

func TestSlotConcurrentSpinAndSettlementAreIdempotent(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx := context.Background()
	now := slotNow()
	key := uuid.NewString()
	if _, e := repo.Config(ctx); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	var ids sync.Map
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, e := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "free", RequestID: key}, now, slotFixed(0))
			if e != nil {
				t.Error(e)
				return
			}
			ids.Store(v.ID, true)
		}()
	}
	wg.Wait()
	count := 0
	var id int64
	ids.Range(func(k, v any) bool { count++; id = k.(int64); return true })
	if count != 1 {
		t.Fatalf("created %d rounds", count)
	}
	var randomCalls atomic.Int32
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			action := "collect"
			if i%2 == 0 {
				action = "double"
			}
			_, e := repo.Settle(ctx, 1, id, action, now, func(int) (int, error) { randomCalls.Add(1); return 0, nil })
			if e != nil {
				t.Error(e)
			}
		}(i)
	}
	wg.Wait()
	if randomCalls.Load() > 1 {
		t.Fatal("double rolled more than once")
	}
	v, e := repo.Settle(ctx, 1, id, "double", now, slotFixed(1))
	if e != nil {
		t.Fatal(e)
	}
	slotCheckBalance(t, db, 1, 10+v.Awarded)
	var plays int
	if e = db.QueryRow(`SELECT plays FROM user_slot_state WHERE user_id=1 AND tier='free'`).Scan(&plays); e != nil || plays != 1 {
		t.Fatalf("plays=%d err=%v", plays, e)
	}
	if _, e = repo.Settle(ctx, 2, id, "collect", now, slotFixed(0)); e != service.ErrSlotNotFound {
		t.Fatalf("cross-user access: %v", e)
	}
	if _, e = repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "premium", RequestID: key}, now, slotFixed(0)); e != service.ErrSlotRequest {
		t.Fatalf("key reused for another tier: %v", e)
	}
}
func TestSlotPendingRewardBlocksAllTiersAndFailedDoublePreservesStake(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx := context.Background()
	now := slotNow()
	v, e := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(8000))
	if e != nil {
		t.Fatal(e)
	}
	if v.Reward != 5 || v.Principal != 5 || v.BalanceAfter != 10 {
		t.Fatalf("wrong pending prize: %+v", v)
	}
	if _, e = repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "free", RequestID: uuid.NewString()}, now, slotFixed(0)); e != service.ErrSlotPending {
		t.Fatalf("allowed another spin: %v", e)
	}
	if _, e = repo.Settle(ctx, 1, v.ID, "double", now, func(int) (int, error) { return 0, fmt.Errorf("entropy failure") }); e == nil {
		t.Fatal("entropy error ignored")
	}
	s, e := repo.Status(ctx, 1, now)
	if e != nil || s.Pending == nil {
		t.Fatalf("pending disappeared on rollback: %+v %v", s, e)
	}
	v, e = repo.Settle(ctx, 1, v.ID, "double", now, slotFixed(1))
	if e != nil {
		t.Fatal(e)
	}
	if v.Status != "double_lost" || v.Awarded != 0 {
		t.Fatalf("double result: %+v", v)
	}
	slotCheckBalance(t, db, 1, 10)
	v, e = repo.Settle(ctx, 1, v.ID, "collect", now, slotFixed(0))
	if e != nil || v.Awarded != 0 {
		t.Fatal("settled failure paid again")
	}
}
func TestSlotExpiryCannotBeDoubledAndSurvivesDisable(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx := context.Background()
	now := slotNow()
	v, e := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "free", RequestID: uuid.NewString()}, now, slotFixed(0))
	if e != nil {
		t.Fatal(e)
	}
	c, e := repo.Config(ctx)
	if e != nil {
		t.Fatal(e)
	}
	c.Enabled = false
	c.Tiers[0].FirstReward = 10
	if e = repo.SaveConfig(ctx, c); e != nil {
		t.Fatal(e)
	}
	v, e = repo.Settle(ctx, 1, v.ID, "double", now.Add(time.Minute), func(int) (int, error) { t.Error("expired double drew randomness"); return 0, nil })
	if e != nil {
		t.Fatal(e)
	}
	if v.Status != "expired" || v.Awarded != .5 {
		t.Fatalf("expiry changed prize: %+v", v)
	}
	s, e := repo.Status(ctx, 1, now.Add(2*time.Minute))
	if e != nil || s.Pending != nil {
		t.Fatalf("expiry status: %+v %v", s, e)
	}
	slotCheckBalance(t, db, 1, 10.5)
}
func TestSlotDailyLimitUncappedBombsAndStreakCrossMidnight(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx := context.Background()
	now := slotNow()
	for i := 0; i < 20; i++ {
		v, e := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "free", RequestID: uuid.NewString()}, now, slotFixed(0))
		if e != nil {
			t.Fatal(e)
		}
		if v.Status == "pending" {
			if _, e = repo.Settle(ctx, 1, v.ID, "collect", now, slotFixed(0)); e != nil {
				t.Fatal(e)
			}
		}
	}
	if _, e := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "free", RequestID: uuid.NewString()}, now, slotFixed(0)); e != service.ErrSlotLimit {
		t.Fatalf("daily limit: %v", e)
	}
	next := now.Add(24 * time.Hour)
	v, e := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "free", RequestID: uuid.NewString()}, next, slotFixed(6000))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = repo.Settle(ctx, 1, v.ID, "collect", next, slotFixed(0)); e != nil {
		t.Fatal(e)
	}
	// The second day's win is retained through midnight; the third day's first win makes two.
	v, e = repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "free", RequestID: uuid.NewString()}, next.Add(24*time.Hour), slotFixed(6000))
	if e != nil || v.Streak != 2 {
		t.Fatalf("cross-day streak: %+v %v", v, e)
	}
	if _, e = db.Exec(`UPDATE users SET balance=1000 WHERE id=3`); e != nil {
		t.Fatal(e)
	}
	for i, want := range []float64{49, 45.55, 42.2725} {
		v, e = repo.Spin(ctx, 3, service.SlotSpinRequest{Tier: "premium", RequestID: uuid.NewString()}, now, slotFixed(9999))
		if e != nil || v.Bomb != want {
			t.Fatalf("bomb %d: %+v %v", i, v, e)
		}
	}
	slotCheckBalance(t, db, 3, 803.1775)
	s, e := repo.Status(ctx, 3, now)
	if e != nil || math.Abs(s.Tiers[2].BombUsed-136.8225) > 1e-7 || math.Abs(s.Tiers[2].MaxBomb-39.158875) > 1e-7 {
		t.Fatalf("bomb totals must not reduce the next penalty: %+v %v", s, e)
	}
	if _, e = repo.Spin(ctx, 2, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, func(int) (int, error) { t.Error("insufficient balance drew outcome"); return 0, nil }); e != service.ErrSlotBalance {
		t.Fatalf("balance check: %v", e)
	}
	s, e = repo.Status(ctx, 2, now)
	if e != nil || s.Tiers[1].Remaining != 5 {
		t.Fatalf("failed attempt consumed play: %+v %v", s, e)
	}
}
func TestSlotStatusExpiresAbandonedRewardsAndStatsMatchLedger(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx := context.Background()
	now := slotNow()
	v, e := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "free", RequestID: uuid.NewString()}, now, slotFixed(0))
	if e != nil {
		t.Fatal(e)
	}
	uids, e := repo.ExpiredUsers(ctx, now.Add(61*time.Second))
	if e != nil || len(uids) != 1 || uids[0] != 1 {
		t.Fatalf("expiry scan: %v %v", uids, e)
	}
	s, e := repo.Status(ctx, 1, now.Add(61*time.Second))
	if e != nil || s.Pending != nil || s.TodayNet != .5 {
		t.Fatalf("expiry state: %+v %v", s, e)
	}
	paid, e := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now.Add(62*time.Second), slotFixed(8000))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = repo.Settle(ctx, 1, paid.ID, "double", now.Add(63*time.Second), slotFixed(0)); e != nil {
		t.Fatal(e)
	}
	stats, e := repo.Stats(ctx, v.Date, "today")
	if e != nil || stats.Rounds != 2 || stats.Players != 1 || stats.FreeAwarded != .5 || stats.PaidCost != 5 || stats.PrincipalReturned != 5 || stats.StakeKept != 0 || stats.PaidAwarded != 10 || stats.PendingRewards != 0 || stats.PlatformNet != -10.5 || stats.FreeNet != -.5 || stats.PaidNet != -10 || stats.DoubleWins != 1 || stats.DoublePlatformNet != -5 {
		t.Fatalf("stats: %+v %v", stats, e)
	}
	if len(stats.ByTier) != 3 || len(stats.Daily) != 1 || len(stats.TopWinners) != 1 || stats.TopWinners[0].UserNet != 10.5 {
		t.Fatalf("breakdown: %+v", stats)
	}
	// Multi-day + bomb + failed double checks across ranges.
	day2 := now.Add(24 * time.Hour)
	if _, e = db.Exec(`UPDATE users SET balance=100 WHERE id=3`); e != nil {
		t.Fatal(e)
	}
	if _, e = repo.Spin(ctx, 3, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, day2, slotFixed(9999)); e != nil {
		t.Fatal(e)
	}
	allStats, e := repo.Stats(ctx, "2026-12-08", "all")
	if e != nil || allStats.Rounds != 3 || allStats.Players != 2 || allStats.StakeKept != 5 || math.Abs(allStats.BombDeducted-2.85) > 1e-7 || math.Abs(allStats.PlatformNet-(-2.65)) > 1e-7 {
		t.Fatalf("allStats: %+v %v", allStats, e)
	}
	if len(allStats.Daily) != 2 || allStats.Daily[0].Date != "2026-12-08" || len(allStats.TopContributors) != 2 || allStats.TopContributors[0].UserID != 3 {
		t.Fatalf("leaderboard/daily: %+v", allStats)
	}
	slotCheckBalance(t, db, 1, 20.5)
}
