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
			v := SlotResult(tier, roll, 1, 0, 100, 0)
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
func TestSlotFirstGuaranteeAndCrossDayStreakRules(t *testing.T) {
	c := DefaultSlotConfig()
	free := c.Tiers[0]
	for _, roll := range []int{0, 9999} {
		v := SlotResult(free, roll, 0, 2, 100, 0)
		if v.Reward != .5 || v.Bomb != 0 || v.StreakBonus != 1 || v.Streak != 3 || v.Status != "pending" {
			t.Fatalf("guarantee: %+v", v)
		}
	}
	v := SlotResult(c.Tiers[1], 5000, 1, 4, 100, 0)
	if v.Outcome != "refund" || v.Streak != 4 || v.Principal != 5 || v.Reward != 0 {
		t.Fatalf("refund: %+v", v)
	}
	v = SlotResult(free, 6000, 1, 6, 100, 0)
	if v.Streak != 0 || v.StreakBonus != 10 {
		t.Fatalf("seven wins: %+v", v)
	}
	for _, roll := range []int{0, 9999} {
		v = SlotResult(free, roll, 1, 4, 100, 0)
		if v.Streak != 0 {
			t.Fatalf("loss must reset streak: %+v", v)
		}
	}
}
func TestSlotBombBoundedByPostFeeBalanceAndBothCaps(t *testing.T) {
	tier := DefaultSlotConfig().Tiers[2]
	for _, tc := range []struct{ balance, used, want float64 }{{100, 0, 4}, {1000, 0, 40}, {1000, 70, 10}, {1000, 80, 0}, {20, 0, 0}, {0, 0, 0}, {100, 100, 0}} {
		if got := SlotMaxBomb(tier, tc.balance, tc.used); got != tc.want {
			t.Fatalf("%+v got %v", tc, got)
		}
	}
}
