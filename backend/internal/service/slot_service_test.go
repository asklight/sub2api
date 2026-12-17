package service

import (
	"math"
	"testing"
)

func TestSlotConfigAndPoolProbabilities(t *testing.T) {
	c := DefaultSlotConfig()
	if e := c.Validate(); e != nil {
		t.Fatal(e)
	}
	for _, tier := range c.Tiers {
		counts := map[string]int{}
		for roll := 0; roll < 10000; roll++ {
			v := SlotResult(tier, roll, 1, 0, 100)
			counts[v.Outcome]++
		}
		for _, o := range tier.Outcomes {
			if counts[o.ID] != o.Probability {
				t.Fatalf("%s %s: got %d want %d", tier.ID, o.ID, counts[o.ID], o.Probability)
			}
		}
	}
	c.Tiers[0].Outcomes[0].Probability++
	if c.Validate() != ErrSlotConfig {
		t.Fatal("accepted invalid probability sum")
	}
	c = DefaultSlotConfig()
	c.Tiers[1].BombRate = math.NaN()
	if c.Validate() != ErrSlotConfig {
		t.Fatal("accepted NaN")
	}
	c = DefaultSlotConfig()
	c.Tiers[2].StreakBonuses[0] = .001
	if c.Validate() != ErrSlotConfig {
		t.Fatal("accepted fractional cent")
	}
}
func TestSlotHighBalancePools(t *testing.T) {
	c := DefaultSlotConfig()
	if c.HighBalanceEnabled || c.HighBalanceThreshold != 200 {
		t.Fatal("new installations must keep the standard pool")
	}
	for i := range c.Tiers {
		target := 765 + i
		c.Tiers[i].HighBalanceBombProbability = &target
	}
	for _, tier := range c.Tiers {
		if got := c.TierForBalance(tier, 500); got.BombProbability() != tier.BombProbability() || got.HighBalanceBombProbability != nil {
			t.Fatal("disabled setting changed the pool")
		}
	}
	c.HighBalanceEnabled = true
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tier := range c.Tiers {
		base, miss := tier.BombProbability(), tier.Outcomes[0].Probability
		for _, balance := range []float64{199.99, 200, 200.00000001, 210} {
			pool := c.TierForBalance(tier, balance)
			wantBomb := base
			if balance > 200 {
				wantBomb = *tier.HighBalanceBombProbability
			}
			counts := map[string]int{}
			for roll := 0; roll < 10000; roll++ {
				counts[SlotResult(pool, roll, 1, 0, balance).Outcome]++
			}
			for _, o := range tier.Outcomes {
				want := o.Probability
				switch o.ID {
				case "miss":
					want = miss - (wantBomb - base)
				case "bomb":
					want = wantBomb
				}
				if counts[o.ID] != want {
					t.Fatalf("%s at %v: %s got %d want %d", tier.ID, balance, o.ID, counts[o.ID], want)
				}
			}
			if tier.BombProbability() != base || tier.Outcomes[0].Probability != miss {
				t.Fatal("changed the original pool")
			}
		}
	}
	free := c.TierForBalance(c.Tiers[0], 201)
	if v := SlotResult(free, 9600, 0, 0, 201); v.Outcome != "guaranteed" || v.Bomb != 0 {
		t.Fatalf("lost the first free guarantee: %+v", v)
	}
	c.Tiers[1].HighBalanceBombProbability = nil
	if c.TierForBalance(c.Tiers[1], 1000).BombProbability() != 100 {
		t.Fatal("unset tier did not inherit its base odds")
	}
}

func TestSlotHighBalanceValidation(t *testing.T) {
	c := DefaultSlotConfig()
	c.HighBalanceEnabled = true
	for _, threshold := range []float64{0, -1, .001, math.NaN(), math.Inf(1), 10001} {
		c.HighBalanceThreshold = threshold
		if c.Validate() != ErrSlotConfig {
			t.Fatalf("accepted threshold %v", threshold)
		}
	}
	c.HighBalanceThreshold = 250.25
	for _, target := range []int{-1, 99, 4801, 10001} {
		c.Tiers[1].HighBalanceBombProbability = &target
		if c.Validate() != ErrSlotConfig {
			t.Fatalf("accepted invalid target %d", target)
		}
	}
	maximum := 4800
	c.Tiers[1].HighBalanceBombProbability = &maximum
	if c.Validate() != nil || c.TierForBalance(c.Tiers[1], 250.25).BombProbability() != 100 || c.TierForBalance(c.Tiers[1], 250.26).Outcomes[0].Probability != 0 {
		t.Fatal("full miss allocation or custom threshold failed")
	}
}

func TestSlotFirstGuaranteeAndCrossDayStreakRules(t *testing.T) {
	c := DefaultSlotConfig()
	free := c.Tiers[0]
	for _, roll := range []int{0, 9999} {
		v := SlotResult(free, roll, 0, 2, 100)
		if v.Reward != .5 || v.Bomb != 0 || v.StreakBonus != 1 || v.Streak != 3 || v.Status != "pending" {
			t.Fatalf("guarantee: %+v", v)
		}
	}
	v := SlotResult(c.Tiers[1], 5000, 1, 4, 100)
	if v.Outcome != "refund" || v.Streak != 4 || v.Principal != 5 || v.Reward != 0 {
		t.Fatalf("refund: %+v", v)
	}
	v = SlotResult(free, 6000, 1, 6, 100)
	if v.Streak != 0 || v.StreakBonus != 10 {
		t.Fatalf("seven wins: %+v", v)
	}
	for _, roll := range []int{0, 9999} {
		v = SlotResult(free, roll, 1, 4, 100)
		if v.Streak != 0 {
			t.Fatalf("loss must reset streak: %+v", v)
		}
	}
}
func TestSlotBombUsesPostFeeBalanceWithoutAmountCaps(t *testing.T) {
	tier := DefaultSlotConfig().Tiers[2]
	for _, tc := range []struct{ balance, want float64 }{{100, 4}, {1000, 49}, {1000000, 49999}, {20, 0}, {0, 0}, {20.00000001, 0}} {
		if got := SlotMaxBomb(tier, tc.balance); got != tc.want {
			t.Fatalf("%+v got %v", tc, got)
		}
	}
	tier.BombRate = 1
	if got := SlotMaxBomb(tier, 100); got != 80 {
		t.Fatalf("100%% penalty must only consume the post-fee balance, got %v", got)
	}
}
func TestNormalizeSlotStatsRange(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		ok       bool
	}{
		{"", "today", true},
		{"today", "today", true},
		{"7d", "7d", true},
		{"30d", "30d", true},
		{"all", "all", true},
		{"90d", "", false},
	} {
		got, err := NormalizeSlotStatsRange(tc.in)
		if tc.ok && (err != nil || got != tc.want) {
			t.Fatalf("%q: got (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
		if !tc.ok && err != ErrSlotRequest {
			t.Fatalf("%q: got err %v, want ErrSlotRequest", tc.in, err)
		}
	}
}
