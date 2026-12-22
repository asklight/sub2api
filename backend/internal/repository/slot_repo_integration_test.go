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
	high := 750
	c.HighBalanceEnabled = true
	c.HighBalanceThreshold = 9.99
	c.Tiers[1].HighBalanceBombProbability = &high
	if err := repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	s, err := repo.Status(ctx, 1, now)
	if err != nil || s.Tiers[1].BombRate != .03 || len(s.Tiers[1].Outcomes) != len(c.Tiers[1].Outcomes) || s.Tiers[1].MaxBomb != .15 {
		t.Fatalf("unexpected status: %+v %v", s, err)
	}
	var req service.SlotSpinRequest
	probeJSON := fmt.Sprintf(`{"tier":"normal","request_id":%q,"expected_bomb_probability":100,"expected_rules_key":"probed"}`, uuid.NewString())
	if err = json.Unmarshal([]byte(probeJSON), &req); err != nil {
		t.Fatal(err)
	}
	noDraw := func(int) (int, error) { t.Fatal("unexpected draw"); return 0, nil }
	slotCheckBalance(t, db, 1, 10)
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
	if err != nil || s.Tiers[1].Remaining != 4 || s.Tiers[1].MaxBomb != 0 {
		t.Fatalf("status after crossing below threshold and cost: %+v %v", s, err)
	}
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	assertNoForbiddenSlotStatusKeys(t, raw)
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
func TestSlotPendingRewardBlocksAllTiersAndFailedDouble(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx := context.Background()
	now := slotNow()
	v, e := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(8000))
	if e != nil {
		t.Fatal(e)
	}
	if v.Outcome != "small" || v.Reward != 10 || v.Principal != 0 || v.Streak != 1 || v.Status != "pending" || v.BalanceAfter != 5 {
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
	if v.Status != "double_lost" || v.Awarded != 0 || v.BalanceAfter != 5 {
		t.Fatalf("double result: %+v", v)
	}
	slotCheckBalance(t, db, 1, 5)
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
	if e != nil || stats.Rounds != 2 || stats.Players != 1 || stats.FreeAwarded != .5 || stats.PaidCost != 5 || stats.PrincipalReturned != 0 || stats.StakeKept != 5 || stats.PaidAwarded != 20 || stats.PendingRewards != 0 || stats.PlatformNet != -15.5 || stats.FreeNet != -.5 || stats.PaidNet != -15 || stats.DoubleWins != 1 || stats.DoublePlatformNet != -10 {
		t.Fatalf("stats: %+v %v", stats, e)
	}
	if len(stats.ByTier) != 3 || len(stats.Daily) != 1 || len(stats.TopWinners) != 1 || stats.TopWinners[0].UserNet != 15.5 {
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
	if e != nil || allStats.Rounds != 3 || allStats.Players != 2 || allStats.StakeKept != 10 || math.Abs(allStats.BombDeducted-2.85) > 1e-7 || math.Abs(allStats.PlatformNet-(-7.65)) > 1e-7 {
		t.Fatalf("allStats: %+v %v", allStats, e)
	}
	if len(allStats.Daily) != 2 || allStats.Daily[0].Date != "2026-12-08" || len(allStats.TopContributors) != 2 || allStats.TopContributors[0].UserID != 3 {
		t.Fatalf("leaderboard/daily: %+v", allStats)
	}
	slotCheckBalance(t, db, 1, 25.5)
}

func assertNoForbiddenSlotStatusKeys(t *testing.T, data []byte) {
	t.Helper()
	forbidden := map[string]bool{
		"probability":                    true,
		"base_bomb_probability":          true,
		"base_bomb_rate":                 true,
		"balance_rule":                   true,
		"balance_rules":                  true,
		"reward_multiplier":              true,
		"rules_key":                      true,
		"high_balance_threshold":         true,
		"low_balance_bomb_probability":   true,
		"high_balance_bomb_probability":  true,
		"super_balance_bomb_probability": true,
		"low_balance_bomb_rate":          true,
		"high_balance_bomb_rate":         true,
		"super_balance_bomb_rate":        true,
	}
	var walk func(any)
	walk = func(node any) {
		switch typed := node.(type) {
		case map[string]any:
			for k, v := range typed {
				if forbidden[k] {
					t.Fatalf("unexpected secret key %q in status JSON: %s", k, string(data))
				}
				walk(v)
			}
		case []any:
			for _, item := range typed {
				walk(item)
			}
		}
	}
	var parsed any
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal status JSON: %v", err)
	}
	walk(parsed)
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
		balance     float64
		bombRate    float64
		miniReward  float64
		smallReward float64
		firstReward float64
	}{
		{49.99, .1, 6, 12, .6},
		{50, .03, 5, 10, .5},
		{200, .03, 5, 10, .5},
		{200.01, .2, 5, 10, .5},
		{500, .2, 5, 10, .5},
		{500.01, .2, 5, 10, .5},
	} {
		if _, err = db.Exec(`UPDATE users SET balance=$1 WHERE id=3`, tc.balance); err != nil {
			t.Fatal(err)
		}
		s, err := repo.Status(ctx, 3, now)
		if err != nil {
			t.Fatal(err)
		}
		tier := s.Tiers[1]
		if tier.BombRate != tc.bombRate || tier.Outcomes[1].Reward != tc.miniReward || tier.Outcomes[2].Reward != tc.smallReward || s.Tiers[0].FirstReward != tc.firstReward || len(tier.Outcomes) != 7 {
			t.Fatalf("status at %v: %+v", tc.balance, s)
		}
		raw, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		assertNoForbiddenSlotStatusKeys(t, raw)
	}

	if _, err = db.Exec(`UPDATE users SET balance=40 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	s, err := repo.Status(ctx, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	normalStatus := s.Tiers[1]
	if normalStatus.BombRate != .1 || normalStatus.Outcomes[1].Reward != 6 || normalStatus.Outcomes[2].Reward != 12 || normalStatus.MaxBomb != 3.5 {
		t.Fatalf("low status effective fields: %+v", normalStatus)
	}
	noDraw := func(int) (int, error) { t.Fatal("retried request drew randomness"); return 0, nil }
	var req service.SlotSpinRequest
	probePayload := fmt.Sprintf(`{"tier":"normal","request_id":%q,"expected_bomb_probability":9999,"expected_rules_key":"probed"}`, uuid.NewString())
	if err = json.Unmarshal([]byte(probePayload), &req); err != nil {
		t.Fatal(err)
	}
	beforeID, err := repo.Spin(ctx, 3, req, now, slotFixed(8150))
	if err != nil || beforeID.Outcome != "small" || beforeID.Reward != 12 || beforeID.Principal != 0 || beforeID.Bomb != 0 {
		t.Fatalf("low spin: %+v %v", beforeID, err)
	}
	slotCheckBalance(t, db, 3, 35)
	updated, err := repo.Spin(ctx, 3, req, now, noDraw)
	if err != nil || updated.ID != beforeID.ID {
		t.Fatalf("idempotent retry after low rule spin: %+v %v", updated, err)
	}
	slotCheckBalance(t, db, 3, 35)
	if _, err = repo.Settle(ctx, 3, beforeID.ID, "collect", now, slotFixed(0)); err != nil {
		t.Fatal(err)
	}
	slotCheckBalance(t, db, 3, 47)

	c.LowBalanceRewardMultiplier = 1.25
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE users SET balance=40 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	spin, err := repo.Spin(ctx, 3, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(8150))
	if err != nil || spin.Reward != 12.5 || spin.Principal != 0 {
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
	if s.Tiers[1].BombRate != .2 || s.Tiers[1].MaxBomb != 59 {
		t.Fatalf("high status: %+v", s.Tiers[1])
	}
	if _, err = db.Exec(`UPDATE users SET balance=600 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	s, err = repo.Status(ctx, 3, now)
	if err != nil {
		t.Fatal(err)
	}
	if s.Tiers[1].BombRate != .2 || s.Tiers[1].MaxBomb != 119 {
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
	if s.Tiers[1].BombRate != .03 || math.Abs(s.Tiers[1].MaxBomb-17.85) > 1e-7 {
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
	// MaxBomb must depend purely on SlotMaxBomb(effective.Tier, balance) even when BombProbability == 0.
	if s.Tiers[2].BombRate != .4 || s.Tiers[2].MaxBomb != 232 || s.Tiers[2].FirstReward != 0 || len(s.Tiers[2].Outcomes) != 7 {
		t.Fatalf("zero current bomb probability must still keep all outcomes and compute max_bomb from bomb_rate: %+v", s.Tiers[2])
	}
	if s.Tiers[0].FirstReward != .5 || len(s.Tiers[0].Outcomes) != 6 {
		t.Fatalf("zero-probability status changed free tier fields: %+v", s.Tiers[0])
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
	if s.Tiers[2].BombRate != disabledCfg.Tiers[2].BombRate || s.Tiers[2].MaxBomb != service.SlotMaxBomb(disabledCfg.Tiers[2], 600) {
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
	if free.BombRate != 0 || free.FirstReward != .63 || free.MaxBomb != 0 || len(free.Outcomes) != len(c.Tiers[0].Outcomes) {
		t.Fatalf("zero low free rule: %+v", free)
	}
	if len(normal.Outcomes) != 7 || normal.Outcomes[1].Reward != 6.25 || normal.Outcomes[2].Reward != 12.5 || normal.BombRate != .25 || normal.MaxBomb != 8.75 {
		t.Fatalf("maximum low pool or post-fee max bomb: %+v", normal)
	}

	freeSpin, err := repo.Spin(ctx, 4, service.SlotSpinRequest{Tier: "free", RequestID: uuid.NewString()}, now, slotFixed(5999))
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

	normalReq := service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}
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
	noDraw := func(int) (int, error) { t.Fatal("retried request drew randomness"); return 0, nil }
	retry, err := repo.Spin(ctx, 4, normalReq, now, noDraw)
	if err != nil || retry.ID != bomb.ID {
		t.Fatalf("bomb retry after rule change: %+v %v", retry, err)
	}
	slotCheckBalance(t, db, 4, 26.25)
	s, err = repo.Status(ctx, 4, now)
	if err != nil || s.Tiers[1].Remaining != 4 {
		t.Fatalf("unexpected play count: %+v %v", s, err)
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
	if premium.BombRate != .05 || premium.MaxBomb != 14 || len(premium.Outcomes) != 7 {
		t.Fatalf("high probability-only status: %+v", premium)
	}
	var legacyHigh service.SlotSpinRequest
	if err = json.Unmarshal([]byte(fmt.Sprintf(`{"tier":"premium","request_id":%q,"expected_bomb_probability":100}`, uuid.NewString())), &legacyHigh); err != nil {
		t.Fatal(err)
	}
	legacySpin, err := repo.Spin(ctx, 4, legacyHigh, now, slotFixed(5000))
	if err != nil || legacySpin.Outcome != "mini" || legacySpin.Principal != 0 || legacySpin.Reward != 20 || legacySpin.Status != "pending" {
		t.Fatalf("legacy high probability request: %+v %v", legacySpin, err)
	}
	slotCheckBalance(t, db, 4, 280)
	if _, err = repo.Settle(ctx, 4, legacySpin.ID, "collect", now, slotFixed(0)); err != nil {
		t.Fatal(err)
	}
	slotCheckBalance(t, db, 4, 300)

	c.Tiers[2].HighBalanceBombRate = &highRate
	if err = repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	s, err = repo.Status(ctx, 4, now)
	if err != nil {
		t.Fatal(err)
	}
	premium = s.Tiers[2]
	if premium.BombRate != .5 || premium.MaxBomb != 140 {
		t.Fatalf("high effective rate and max bomb: %+v", premium)
	}
	highBomb, err := repo.Spin(ctx, 4, service.SlotSpinRequest{Tier: "premium", RequestID: uuid.NewString()}, now, slotFixed(9000))
	if err != nil || highBomb.Outcome != "bomb" || highBomb.Bomb != 140 {
		t.Fatalf("high bomb probability and rate not applied on spin: %+v %v", highBomb, err)
	}
	slotCheckBalance(t, db, 4, 140)
}

func TestSlotLegacyConfigMigrationAndMiniSettlement(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx, now := context.Background(), slotNow()

	prodLegacyJSON := `{
		"enabled": true,
		"high_balance_enabled": false,
		"high_balance_threshold": 200,
		"low_balance_enabled": false,
		"low_balance_threshold": 50,
		"super_balance_enabled": false,
		"super_balance_threshold": 500,
		"low_balance_reward_multiplier": 1.25,
		"tiers": [
			{
				"id": "free",
				"cost": 0,
				"daily_limit": 20,
				"bomb_rate": 0.02,
				"first_reward": 0.5,
				"streak_bonuses": [1, 2.5, 10],
				"outcomes": [
					{"id": "miss", "kind": "miss", "probability": 5700, "reward": 0},
					{"id": "small", "kind": "win", "probability": 3000, "reward": 0.5},
					{"id": "medium", "kind": "win", "probability": 800, "reward": 2.5},
					{"id": "large", "kind": "win", "probability": 150, "reward": 10},
					{"id": "jackpot", "kind": "win", "probability": 50, "reward": 50},
					{"id": "bomb", "kind": "bomb", "probability": 300, "reward": 0}
				]
			},
			{
				"id": "normal",
				"cost": 5,
				"daily_limit": 10,
				"bomb_rate": 0.03,
				"first_reward": 0,
				"streak_bonuses": [5, 15, 50],
				"outcomes": [
					{"id": "miss", "kind": "miss", "probability": 4500, "reward": 0},
					{"id": "refund", "kind": "refund", "probability": 3200, "reward": 0},
					{"id": "small", "kind": "win", "probability": 1500, "reward": 7.5},
					{"id": "medium", "kind": "win", "probability": 500, "reward": 15},
					{"id": "large", "kind": "win", "probability": 150, "reward": 30},
					{"id": "jackpot", "kind": "win", "probability": 50, "reward": 90},
					{"id": "bomb", "kind": "bomb", "probability": 100, "reward": 0}
				]
			},
			{
				"id": "premium",
				"cost": 20,
				"daily_limit": 20,
				"bomb_rate": 0.05,
				"first_reward": 0,
				"streak_bonuses": [20, 60, 200],
				"outcomes": [
					{"id": "miss", "kind": "miss", "probability": 4500, "reward": 0},
					{"id": "refund", "kind": "refund", "probability": 3200, "reward": 0},
					{"id": "small", "kind": "win", "probability": 1500, "reward": 30},
					{"id": "medium", "kind": "win", "probability": 500, "reward": 60},
					{"id": "large", "kind": "win", "probability": 150, "reward": 120},
					{"id": "jackpot", "kind": "win", "probability": 50, "reward": 360},
					{"id": "bomb", "kind": "bomb", "probability": 100, "reward": 0}
				]
			}
		]
	}`
	if _, err := db.Exec(`INSERT INTO slot_settings(id, config) VALUES(1, $1::jsonb) ON CONFLICT(id) DO UPDATE SET config=EXCLUDED.config`, prodLegacyJSON); err != nil {
		t.Fatal(err)
	}

	cfg, err := repo.Config(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Tiers[1].Outcomes[1].ID != "mini" || cfg.Tiers[1].Outcomes[1].Kind != "win" || cfg.Tiers[1].Outcomes[1].Reward != 5 || cfg.Tiers[1].Outcomes[2].Reward != 12.5 {
		t.Fatalf("normal tier not migrated: %+v", cfg.Tiers[1].Outcomes)
	}
	if cfg.Tiers[2].Outcomes[1].ID != "mini" || cfg.Tiers[2].Outcomes[1].Reward != 20 || cfg.Tiers[2].Outcomes[5].Reward != 380 {
		t.Fatalf("premium tier not migrated: %+v", cfg.Tiers[2].Outcomes)
	}

	if _, err = db.Exec(`UPDATE users SET balance=100 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	// Build streak to 2 with two small wins (roll 7700 under migrated normal pool).
	for wantStreak := 1; wantStreak <= 2; wantStreak++ {
		w, err := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(7700))
		if err != nil || w.Outcome != "small" || w.Principal != 0 || w.Reward != 12.5 || w.Streak != wantStreak {
			t.Fatalf("small win %d: %+v %v", wantStreak, w, err)
		}
		if _, err = repo.Settle(ctx, 1, w.ID, "collect", now, slotFixed(0)); err != nil {
			t.Fatal(err)
		}
	}
	slotCheckBalance(t, db, 1, 115)

	// mini preserves streak=2, sets Principal=0, Status="pending", and can be doubled (win) or doubled (lose) or collected.
	miniWin, err := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(5000))
	if err != nil || miniWin.Outcome != "mini" || miniWin.Principal != 0 || miniWin.Reward != 5 || miniWin.Status != "pending" || miniWin.Streak != 2 || miniWin.StreakBonus != 0 || miniWin.BalanceAfter != 110 {
		t.Fatalf("mini spin before double win: %+v %v", miniWin, err)
	}
	settled, err := repo.Settle(ctx, 1, miniWin.ID, "double", now, slotFixed(0))
	if err != nil || settled.Status != "doubled" || settled.Awarded != 10 || settled.BalanceAfter != 120 {
		t.Fatalf("mini double win: %+v %v", settled, err)
	}
	slotCheckBalance(t, db, 1, 120)

	miniLose, err := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(5000))
	if err != nil || miniLose.Streak != 2 || miniLose.BalanceAfter != 115 {
		t.Fatalf("mini spin before double loss: %+v %v", miniLose, err)
	}
	settled, err = repo.Settle(ctx, 1, miniLose.ID, "double", now, slotFixed(1))
	if err != nil || settled.Status != "double_lost" || settled.Awarded != 0 || settled.BalanceAfter != 115 {
		t.Fatalf("mini double loss: %+v %v", settled, err)
	}
	slotCheckBalance(t, db, 1, 115)

	miniCollect, err := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(5000))
	if err != nil || miniCollect.Streak != 2 || miniCollect.BalanceAfter != 110 {
		t.Fatalf("mini spin before collect: %+v %v", miniCollect, err)
	}
	settled, err = repo.Settle(ctx, 1, miniCollect.ID, "collect", now, slotFixed(0))
	if err != nil || settled.Status != "collected" || settled.Awarded != 5 || settled.BalanceAfter != 115 {
		t.Fatalf("mini collect: %+v %v", settled, err)
	}

	// Next non-mini win advances streak from preserved 2 -> 3 and grants streak bonus.
	third, err := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(7700))
	if err != nil || third.Streak != 3 || third.StreakBonus != 5 || third.Principal != 0 {
		t.Fatalf("third win after mini did not preserve streak=2: %+v %v", third, err)
	}
	settled, err = repo.Settle(ctx, 1, third.ID, "collect", now, slotFixed(0))
	if err != nil || settled.Awarded != 17.5 || settled.BalanceAfter != 127.5 {
		t.Fatalf("third win collect: %+v %v", settled, err)
	}

	// Low-balance multiplier also applies to mini.
	cfg.LowBalanceEnabled = true
	if err = repo.SaveConfig(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE users SET balance=40 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	lowMini, err := repo.Spin(ctx, 3, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(5000))
	if err != nil || lowMini.Outcome != "mini" || lowMini.Principal != 0 || lowMini.Reward != 6.25 || lowMini.BalanceAfter != 35 {
		t.Fatalf("low balance mini: %+v %v", lowMini, err)
	}
	if _, err = repo.Settle(ctx, 3, lowMini.ID, "collect", now, slotFixed(0)); err != nil {
		t.Fatal(err)
	}
	slotCheckBalance(t, db, 3, 41.25)
}

func TestSlotStatsMixedHistoricalRefundAndNewMini(t *testing.T) {
	db := slotTestDB(t)
	repo := NewSlotRepository(db)
	ctx, now := context.Background(), slotNow()
	if _, err := repo.Config(ctx); err != nil {
		t.Fatal(err)
	}

	// Seed 3 historical rows for user 2 using the legacy principal-returned model.
	for _, row := range []struct {
		outcome   string
		principal float64
		reward    float64
		streak    int
		status    string
		awarded   float64
	}{
		{"refund", 5, 0, 0, "settled", 0},
		{"small", 5, 5, 1, "collected", 5},
		{"small", 5, 5, 2, "double_lost", 0},
	} {
		if _, err := db.Exec(
			`INSERT INTO user_slot_rounds(user_id,request_id,play_date,tier,outcome,cost,principal,reward,streak_bonus,bomb,streak,status,awarded,balance_after,created_at,expires_at,settled_at) VALUES(2,$1::uuid,'2026-12-07','normal',$2,5,$3,$4,0,0,$5,$6,$7,0,$8,$9,$8)`,
			uuid.NewString(), row.outcome, row.principal, row.reward, row.streak, row.status, row.awarded, now, now.Add(time.Minute),
		); err != nil {
			t.Fatal(err)
		}
	}

	// Run 3 new-model spins for user 1: mini collect, mini double win, small double loss.
	if _, err := db.Exec(`UPDATE users SET balance=100 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	r1, err := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(5000))
	if err != nil || r1.Outcome != "mini" || r1.Principal != 0 {
		t.Fatalf("new mini 1: %+v %v", r1, err)
	}
	if _, err = repo.Settle(ctx, 1, r1.ID, "collect", now, slotFixed(0)); err != nil {
		t.Fatal(err)
	}
	r2, err := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(5000))
	if err != nil || r2.Outcome != "mini" || r2.Principal != 0 {
		t.Fatalf("new mini 2: %+v %v", r2, err)
	}
	if _, err = repo.Settle(ctx, 1, r2.ID, "double", now, slotFixed(0)); err != nil {
		t.Fatal(err)
	}
	r3, err := repo.Spin(ctx, 1, service.SlotSpinRequest{Tier: "normal", RequestID: uuid.NewString()}, now, slotFixed(8000))
	if err != nil || r3.Outcome != "small" || r3.Principal != 0 {
		t.Fatalf("new small 3: %+v %v", r3, err)
	}
	if _, err = repo.Settle(ctx, 1, r3.ID, "double", now, slotFixed(1)); err != nil {
		t.Fatal(err)
	}
	slotCheckBalance(t, db, 1, 100)

	stats, err := repo.Stats(ctx, "2026-12-07", "today")
	if err != nil {
		t.Fatal(err)
	}
	if stats.Rounds != 6 || stats.Players != 2 || stats.PaidCost != 30 || stats.PrincipalReturned != 15 || stats.StakeKept != 15 || stats.PaidAwarded != 20 || stats.PlatformNet != -5 || stats.PaidNet != -5 || stats.DoubleWins != 1 || stats.DoubleLosses != 2 || stats.DoublePlatformNet != 10 {
		t.Fatalf("mixed historical+new stats mismatch: %+v", stats)
	}
	s1, err := repo.Status(ctx, 1, now)
	if err != nil || s1.TodayNet != 0 {
		t.Fatalf("user 1 today_net mismatch: %+v %v", s1, err)
	}
	s2, err := repo.Status(ctx, 2, now)
	if err != nil || s2.TodayNet != 5 {
		t.Fatalf("user 2 today_net mismatch: %+v %v", s2, err)
	}
}
