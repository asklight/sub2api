package repository

import (
	"context"
	"database/sql"
	"encoding/json"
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
	if err != nil || s.HighBalanceThreshold != 9.99 || s.Tiers[1].BaseBombProbability != base || s.Tiers[1].BaseBombRate != .03 || s.Tiers[1].BombProbability() != high || s.Tiers[2].BombProbability() != base {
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

func TestSlotThreeBalanceRulesConfigStatusAndSpin(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx, now := context.Background(), slotNow()
	if _, err := repo.Config(ctx); err != nil {
		t.Fatal(err)
	}
	var stored []byte
	if err := db.QueryRow(`SELECT config FROM slot_settings WHERE id=1`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(stored, &object); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"low_balance_enabled", "low_balance_threshold", "super_balance_enabled", "super_balance_threshold", "low_balance_reward_multiplier"} {
		delete(object, key)
	}
	legacy, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE slot_settings SET config=$1::jsonb WHERE id=1`, string(legacy)); err != nil {
		t.Fatal(err)
	}
	c, err := repo.Config(ctx)
	if err != nil || c.LowBalanceEnabled || c.LowBalanceThreshold != 50 || c.SuperBalanceEnabled || c.SuperBalanceThreshold != 500 || c.LowBalanceRewardMultiplier != 1.2 {
		t.Fatalf("legacy settings: %+v %v", c, err)
	}

	lowProbability, highProbability, superProbability := 50, 1500, 2500
	lowRate, highRate, superRate := .1, .2, .4
	free := &c.Tiers[0]
	free.LowBalanceBombProbability = &lowProbability
	free.HighBalanceBombProbability = &highProbability
	free.SuperBalanceBombProbability = &superProbability
	free.LowBalanceBombRate = &lowRate
	free.HighBalanceBombRate = &highRate
	free.SuperBalanceBombRate = &superRate
	normal := &c.Tiers[1]
	normal.LowBalanceBombProbability = &lowProbability
	normal.LowBalanceBombRate = &lowRate
	normal.HighBalanceBombRate = &highRate
	c.LowBalanceEnabled, c.HighBalanceEnabled, c.SuperBalanceEnabled = true, true, true
	c.LowBalanceThreshold, c.HighBalanceThreshold, c.SuperBalanceThreshold = 50, 200, 500
	c.LowBalanceRewardMultiplier = 1.2
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		balance float64
		rule    string
		mult    float64
	}{
		{49.99, service.SlotBalanceRuleLow, 1.2},
		{50, service.SlotBalanceRuleBase, 1},
		{200, service.SlotBalanceRuleBase, 1},
		{200.01, service.SlotBalanceRuleHigh, 1},
		{500, service.SlotBalanceRuleHigh, 1},
		{500.01, service.SlotBalanceRuleSuper, 1},
	} {
		if _, err = db.Exec(`UPDATE users SET balance=$1 WHERE id=3`, tc.balance); err != nil {
			t.Fatal(err)
		}
		s, err := repo.Status(ctx, 3, now)
		if err != nil {
			t.Fatal(err)
		}
		tier := s.Tiers[1]
		if tier.BalanceRule != tc.rule || tier.RewardMultiplier != tc.mult || tier.RulesKey == "" || len(tier.BalanceRules) != 3 {
			t.Fatalf("status at %v: %+v", tc.balance, tier)
		}
		if tier.BalanceRules[0].ID != "low" || tier.BalanceRules[1].ID != "high" || tier.BalanceRules[2].ID != "super" {
			t.Fatalf("balance rules order: %+v", tier.BalanceRules)
		}
		if tier.BalanceRules[0].BombProbability != 50 || tier.BalanceRules[0].BombRate != .1 || tier.BalanceRules[0].RewardMultiplier != 1.2 {
			t.Fatalf("low effective rule: %+v", tier.BalanceRules[0])
		}
		if tier.BalanceRules[1].BombProbability != 100 || tier.BalanceRules[1].BombRate != .2 {
			t.Fatalf("high effective rule did not inherit base probability: %+v", tier.BalanceRules[1])
		}
		if tier.BalanceRules[2].BombProbability != 100 || tier.BalanceRules[2].BombRate != .2 {
			t.Fatalf("super effective rule did not inherit high rate: %+v", tier.BalanceRules[2])
		}
	}

	if _, err = db.Exec(`UPDATE users SET balance=40 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	s, err := repo.Status(ctx, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	normalStatus := s.Tiers[1]
	if normalStatus.BombProbability() != 50 || normalStatus.BaseBombRate != .03 || normalStatus.Outcomes[2].Reward != 6 || normalStatus.MaxBomb != 3.5 || normalStatus.BalanceRules[0].BombProbability != 50 || normalStatus.BalanceRules[0].BombRate != .1 {
		t.Fatalf("low status effective fields: %+v", normalStatus)
	}
	noDraw := func(int) (int, error) { t.Fatal("rejected request drew randomness"); return 0, nil }
	req := service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString(), ExpectedBombProbability: new(int)}
	*req.ExpectedBombProbability = normalStatus.BombProbability()
	if _, err = repo.Spin(ctx, 3, req, now, noDraw); err != service.ErrSlotOddsChanged {
		t.Fatalf("new low rule accepted without key: %v", err)
	}
	slotCheckBalance(t, db, 3, 40)
	req.ExpectedRulesKey = normalStatus.RulesKey
	beforeID, err := repo.Spin(ctx, 3, req, now, slotFixed(8150))
	if err != nil || beforeID.Outcome != "small" || beforeID.Reward != 6 || beforeID.Bomb != 0 {
		t.Fatalf("low spin: %+v %v", beforeID, err)
	}
	slotCheckBalance(t, db, 3, 40)
	updated, err := repo.Spin(ctx, 3, req, now, noDraw)
	if err != nil || updated.ID != beforeID.ID {
		t.Fatalf("idempotent retry after low rule changed: %+v %v", updated, err)
	}
	slotCheckBalance(t, db, 3, 40)
	if _, err = repo.Settle(ctx, 3, beforeID.ID, "collect", now, slotFixed(0)); err != nil {
		t.Fatal(err)
	}
	slotCheckBalance(t, db, 3, 46)

	c.LowBalanceRewardMultiplier = 1.25
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE users SET balance=40 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	stale := service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString(), ExpectedRulesKey: normalStatus.RulesKey, ExpectedBombProbability: req.ExpectedBombProbability}
	if _, err = repo.Spin(ctx, 3, stale, now, noDraw); err != service.ErrSlotOddsChanged {
		t.Fatalf("old key accepted after reward multiplier change: %v", err)
	}
	slotCheckBalance(t, db, 3, 40)
	s, err = repo.Status(ctx, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	req = service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString(), ExpectedRulesKey: s.Tiers[1].RulesKey, ExpectedBombProbability: req.ExpectedBombProbability}
	spin, err := repo.Spin(ctx, 3, req, now, slotFixed(8150))
	if err != nil || spin.Reward != 6.25 {
		t.Fatalf("multiplied win: %+v %v", spin, err)
	}

	c.LowBalanceEnabled = false
	c.HighBalanceEnabled, c.SuperBalanceEnabled = true, true
	c.LowBalanceThreshold = 0
	for i := range c.Tiers {
		c.Tiers[i].HighBalanceBombProbability = nil
		c.Tiers[i].SuperBalanceBombProbability = nil
		c.Tiers[i].SuperBalanceBombRate = nil
	}
	high := &c.Tiers[1]
	tmpProbability := 1600
	high.HighBalanceBombProbability = &tmpProbability
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE users SET balance=300 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	s, err = repo.Status(ctx, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tiers[1].BalanceRule != "high" || s.Tiers[1].BombProbability() != 1600 || s.Tiers[1].BombRate != .2 || len(s.Tiers[1].BalanceRules) != 2 {
		t.Fatalf("high status: %+v", s.Tiers[1])
	}
	if _, err = db.Exec(`UPDATE users SET balance=600 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	s, err = repo.Status(ctx, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tiers[1].BalanceRule != "super" || s.Tiers[1].BombProbability() != 1600 || s.Tiers[1].BombRate != .2 || s.Tiers[1].BalanceRules[1].BombProbability != 1600 || s.Tiers[1].BalanceRules[1].BombRate != .2 {
		t.Fatalf("super per-field inheritance from high: %+v", s.Tiers[1])
	}

	c.HighBalanceEnabled = false
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE users SET balance=600 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	s, err = repo.Status(ctx, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tiers[1].BalanceRule != "super" || s.Tiers[1].BombProbability() != 100 || s.Tiers[1].BombRate != .03 || len(s.Tiers[1].BalanceRules) != 1 {
		t.Fatalf("super fallback when high disabled: %+v", s.Tiers[1])
	}

	zeroProbability, targetRate := 0, .4
	c.HighBalanceEnabled, c.SuperBalanceEnabled = false, true
	c.SuperBalanceThreshold = 500
	c.Tiers[2].SuperBalanceBombProbability = &zeroProbability
	c.Tiers[2].SuperBalanceBombRate = &targetRate
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE users SET balance=600 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	s, err = repo.Status(ctx, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tiers[2].BalanceRule != "super" || s.Tiers[2].BombProbability() != 0 || s.Tiers[2].BombRate != .4 || s.Tiers[2].BaseBombRate != .05 || s.Tiers[2].MaxBomb != 0 || s.Tiers[2].FirstReward != 0 {
		t.Fatalf("zero current bomb probability must report zero max_bomb without changing first-spin fields: %+v", s.Tiers[2])
	}
	if s.Tiers[0].FirstReward != .5 || s.Tiers[0].BombProbability() != 300 {
		t.Fatalf("zero-probability status changed regular first-spin fields: %+v", s.Tiers[0])
	}

	disabledCfg := service.DefaultSlotConfig()
	legacyHighProbability, legacyHighRate := 9000, .8
	legacySuperProbability, legacySuperRate := 9500, .9
	disabledCfg.Tiers[2].HighBalanceBombProbability = &legacyHighProbability
	disabledCfg.Tiers[2].HighBalanceBombRate = &legacyHighRate
	disabledCfg.Tiers[2].SuperBalanceBombProbability = &legacySuperProbability
	disabledCfg.Tiers[2].SuperBalanceBombRate = &legacySuperRate
	if err = repo.SaveConfig(ctx, disabledCfg); err != nil {
		t.Fatalf("disabled rules rejected a valid saved percentage above the active cap: %v", err)
	}
	disabledCfg.HighBalanceEnabled = true
	if err = repo.SaveConfig(ctx, disabledCfg); err != service.ErrSlotConfig {
		t.Fatalf("enabled high rule accepted above-cap percentage: %v", err)
	}
	disabledCfg.HighBalanceEnabled = false
	disabledCfg.SuperBalanceEnabled = true
	disabledCfg.Tiers[2].SuperBalanceBombProbability = nil
	disabledCfg.Tiers[2].SuperBalanceBombRate = nil
	if err = repo.SaveConfig(ctx, disabledCfg); err != nil {
		t.Fatalf("super-only rule rejected disabled high values or base fallback: %v", err)
	}
	if _, err = db.Exec(`UPDATE users SET balance=600 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	s, err = repo.Status(ctx, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tiers[2].BalanceRule != "super" || s.Tiers[2].BombProbability() != disabledCfg.Tiers[2].BombProbability() || s.Tiers[2].BombRate != disabledCfg.Tiers[2].BombRate || s.Tiers[2].BaseBombRate != disabledCfg.Tiers[2].BombRate {
		t.Fatalf("super rule without enabled high must fall back to base: %+v", s.Tiers[2])
	}
}

func TestSlotLowBombFirstGuaranteeHighRateAndIdempotency(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx, now := context.Background(), slotNow()
	c, err := repo.Config(ctx)
	if err != nil {
		t.Fatal(err)
	}
	zeroProbability, zeroRate := 0, 0.0
	maxProbability, lowRate := 4800, .25
	highProbability := 1600
	highRate := .5
	c.LowBalanceEnabled, c.HighBalanceEnabled, c.SuperBalanceEnabled = true, true, false
	c.LowBalanceThreshold, c.HighBalanceThreshold, c.SuperBalanceThreshold = 50, 200, 500
	c.LowBalanceRewardMultiplier = 1.25
	c.Tiers[0].LowBalanceBombProbability = &zeroProbability
	c.Tiers[0].LowBalanceBombRate = &zeroRate
	c.Tiers[1].LowBalanceBombProbability = &maxProbability
	c.Tiers[1].LowBalanceBombRate = &lowRate
	c.Tiers[2].HighBalanceBombProbability = &highProbability
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE users SET balance=40 WHERE id=4`); err != nil {
		t.Fatal(err)
	}
	s, err := repo.Status(ctx, 4, now)
	if err != nil {
		t.Fatal(err)
	}
	free, normal := s.Tiers[0], s.Tiers[1]
	if free.BalanceRule != "low" || free.BombProbability() != 0 || free.BombRate != 0 || free.BaseBombRate != .02 || free.FirstReward != .63 || free.MaxBomb != 0 || free.BalanceRules[0].BombProbability != 0 || free.BalanceRules[0].BombRate != 0 {
		t.Fatalf("zero low free rule: %+v", free)
	}
	total := 0
	for i, outcome := range normal.Outcomes {
		total += outcome.Probability
		if i != 0 && i != len(normal.Outcomes)-1 && outcome.Probability != c.Tiers[1].Outcomes[i].Probability {
			t.Fatalf("low rule changed non-miss/bomb probability for %s", outcome.ID)
		}
	}
	if total != 10000 || normal.Outcomes[0].Probability != 0 || normal.BombProbability() != 4800 || normal.Outcomes[2].Reward != 6.25 || normal.BombRate != .25 || normal.MaxBomb != 8.75 || normal.BalanceRules[0].BombProbability != 4800 || normal.BalanceRules[0].BombRate != .25 {
		t.Fatalf("maximum low pool or post-fee max bomb: %+v", normal)
	}

	freeSpin, err := repo.Spin(ctx, 4, service.SlotSpinRequest{Tier: "free", RequestID: uuid.NewString(), ExpectedRulesKey: free.RulesKey}, now, slotFixed(5999))
	if err != nil || freeSpin.Outcome != "guaranteed" || freeSpin.Reward != .63 || freeSpin.Bomb != 0 || freeSpin.Principal != 0 || freeSpin.StreakBonus != 0 {
		t.Fatalf("low first guarantee: %+v %v", freeSpin, err)
	}
	if _, err = repo.Settle(ctx, 4, freeSpin.ID, "collect", now, slotFixed(0)); err != nil {
		t.Fatal(err)
	}
	slotCheckBalance(t, db, 4, 40.63)
	if _, err = db.Exec(`UPDATE users SET balance=40 WHERE id=4`); err != nil {
		t.Fatal(err)
	}

	normalReq := service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString(), ExpectedRulesKey: normal.RulesKey}
	bomb, err := repo.Spin(ctx, 4, normalReq, now, slotFixed(8000))
	if err != nil || bomb.Outcome != "bomb" || bomb.Principal != 0 || bomb.Reward != 0 || bomb.Bomb != 8.75 || bomb.BalanceAfter != 26.25 {
		t.Fatalf("low post-fee bomb: %+v %v", bomb, err)
	}
	slotCheckBalance(t, db, 4, 26.25)

	changedRate := .1
	c.Tiers[1].LowBalanceBombRate = &changedRate
	c.LowBalanceRewardMultiplier = 1.5
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	noDraw := func(int) (int, error) { t.Fatal("rejected or retried request drew randomness"); return 0, nil }
	retry, err := repo.Spin(ctx, 4, normalReq, now, noDraw)
	if err != nil || retry.ID != bomb.ID {
		t.Fatalf("bomb retry after rule change: %+v %v", retry, err)
	}
	slotCheckBalance(t, db, 4, 26.25)
	if _, err = repo.Spin(ctx, 4, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString(), ExpectedRulesKey: normal.RulesKey}, now, noDraw); err != service.ErrSlotOddsChanged {
		t.Fatalf("old rules key accepted after rate or reward change: %v", err)
	}
	slotCheckBalance(t, db, 4, 26.25)
	s, err = repo.Status(ctx, 4, now)
	if err != nil || s.Tiers[1].Remaining != 4 {
		t.Fatalf("rejected request changed play count: %+v %v", s, err)
	}

	if _, err = db.Exec(`UPDATE users SET balance=300 WHERE id=4`); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Settle(ctx, 4, bomb.ID, "collect", now, slotFixed(0)); err != nil {
		t.Fatal(err)
	}
	slotCheckBalance(t, db, 4, 300)
	if _, err = db.Exec(`UPDATE users SET balance=300 WHERE id=4`); err != nil {
		t.Fatal(err)
	}
	s, err = repo.Status(ctx, 4, now)
	if err != nil {
		t.Fatal(err)
	}
	premium := s.Tiers[2]
	if premium.BalanceRule != "high" || premium.BombProbability() != highProbability || premium.BombRate != .05 || premium.BaseBombRate != .05 || premium.MaxBomb != 14 || len(premium.BalanceRules) != 2 {
		t.Fatalf("high probability-only status: %+v", premium)
	}
	legacyHigh := service.SlotSpinRequest{Tier: "premium", RequestID: uuid.NewString(), ExpectedBombProbability: &highProbability}
	legacySpin, err := repo.Spin(ctx, 4, legacyHigh, now, slotFixed(5000))
	if err != nil || legacySpin.Outcome != "refund" {
		t.Fatalf("legacy high probability request: %+v %v", legacySpin, err)
	}
	slotCheckBalance(t, db, 4, 300)
	if _, err = repo.Settle(ctx, 4, legacySpin.ID, "collect", now, slotFixed(0)); err != nil {
		t.Fatal(err)
	}

	c.Tiers[2].HighBalanceBombRate = &highRate
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = repo.Spin(ctx, 4, service.SlotSpinRequest{Tier: "premium", RequestID: uuid.NewString(), ExpectedBombProbability: &highProbability}, now, noDraw); err != service.ErrSlotOddsChanged {
		t.Fatalf("changed high rate accepted without rules key: %v", err)
	}
	if _, err = repo.Spin(ctx, 4, service.SlotSpinRequest{Tier: "premium", RequestID: uuid.NewString(), ExpectedRulesKey: premium.RulesKey}, now, noDraw); err != service.ErrSlotOddsChanged {
		t.Fatalf("old high rules key accepted after rate-only change: %v", err)
	}
	slotCheckBalance(t, db, 4, 300)
	s, err = repo.Status(ctx, 4, now)
	if err != nil {
		t.Fatal(err)
	}
	premium = s.Tiers[2]
	if premium.BombRate != .5 || premium.BaseBombRate != .05 || premium.MaxBomb != 140 || premium.BalanceRules[1].BombRate != .5 {
		t.Fatalf("high effective rate and max bomb: %+v", premium)
	}
	freshHigh := service.SlotSpinRequest{Tier: "premium", RequestID: uuid.NewString(), ExpectedRulesKey: premium.RulesKey, ExpectedBombProbability: &highProbability}
	if _, err = repo.Spin(ctx, 4, freshHigh, now, slotFixed(5000)); err != nil {
		t.Fatalf("fresh high rules key rejected: %v", err)
	}
	slotCheckBalance(t, db, 4, 300)
}
