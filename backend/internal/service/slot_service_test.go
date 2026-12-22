package service

import (
	"encoding/json"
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
	for _, target := range []int{-1, 4801, 10001} {
		c.Tiers[1].HighBalanceBombProbability = &target
		if c.Validate() != ErrSlotConfig {
			t.Fatalf("accepted invalid target %d", target)
		}
	}
	belowBase := 99
	c.Tiers[1].HighBalanceBombProbability = &belowBase
	if c.Validate() != nil || c.TierForBalance(c.Tiers[1], 250.26).BombProbability() != belowBase {
		t.Fatal("bomb probability below the base pool must be allowed")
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
	if v.Outcome != "mini" || v.Status != "pending" || v.Streak != 4 || v.StreakBonus != 0 || v.Principal != 0 || v.Reward != 5 {
		t.Fatalf("mini: %+v", v)
	}
	// mini must never increment streak to 3/5/7 or reset at 7.
	for _, st := range []int{0, 2, 4, 6} {
		mini := SlotResult(c.Tiers[1], 5000, 1, st, 100)
		if mini.Outcome != "mini" || mini.Status != "pending" || mini.Streak != st || mini.StreakBonus != 0 || mini.Principal != 0 || mini.Reward != 5 {
			t.Fatalf("mini streak %d: %+v", st, mini)
		}
	}
	// Paid win (non-mini) has Principal == 0 and increments streak.
	small := SlotResult(c.Tiers[1], 8000, 1, 2, 100)
	if small.Outcome != "small" || small.Status != "pending" || small.Principal != 0 || small.Reward != 10 || small.Streak != 3 || small.StreakBonus != 5 {
		t.Fatalf("paid small win: %+v", small)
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

func TestSlotBalanceRuleDefaultsAndLegacyJSON(t *testing.T) {
	c := DefaultSlotConfig()
	if c.LowBalanceEnabled || c.LowBalanceThreshold != 50 || c.SuperBalanceEnabled || c.SuperBalanceThreshold != 500 || c.LowBalanceRewardMultiplier != 1.2 {
		t.Fatalf("unexpected balance-rule defaults: %+v", c)
	}
	if c.HighBalanceEnabled || c.HighBalanceThreshold != 200 {
		t.Fatalf("unexpected high balance defaults: %+v", c)
	}

	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]json.RawMessage
	if err = json.Unmarshal(raw, &object); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"low_balance_enabled", "low_balance_threshold", "super_balance_enabled", "super_balance_threshold", "low_balance_reward_multiplier"} {
		delete(object, key)
	}
	legacy, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	var decoded SlotConfig
	if err = json.Unmarshal(legacy, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.LowBalanceEnabled || decoded.LowBalanceThreshold != 50 || decoded.SuperBalanceEnabled || decoded.SuperBalanceThreshold != 500 || decoded.LowBalanceRewardMultiplier != 1.2 {
		t.Fatalf("legacy JSON did not receive defaults: %+v", decoded)
	}
	if err = decoded.Validate(); err != nil {
		t.Fatal(err)
	}

	delete(object, "high_balance_enabled")
	delete(object, "high_balance_threshold")
	legacy, err = json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	decoded = SlotConfig{}
	if err = json.Unmarshal(legacy, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.HighBalanceEnabled || decoded.HighBalanceThreshold != DefaultSlotBalanceThreshold {
		t.Fatalf("pre-balance-rule JSON did not receive high defaults: %+v", decoded)
	}

	legacyHigh := DefaultSlotConfig()
	legacyHigh.HighBalanceEnabled = true
	legacyHigh.HighBalanceThreshold = 200
	target := 1000
	for i := range legacyHigh.Tiers {
		legacyHigh.Tiers[i].HighBalanceBombProbability = &target
	}
	raw, err = json.Marshal(legacyHigh)
	if err != nil {
		t.Fatal(err)
	}
	object = nil
	if err = json.Unmarshal(raw, &object); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"low_balance_enabled", "low_balance_threshold", "super_balance_enabled", "super_balance_threshold", "low_balance_reward_multiplier"} {
		delete(object, key)
	}
	legacy, err = json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	var oldHigh SlotConfig
	if err = json.Unmarshal(legacy, &oldHigh); err != nil {
		t.Fatal(err)
	}
	if err = oldHigh.Validate(); err != nil {
		t.Fatal(err)
	}
	if !oldHigh.HighBalanceEnabled || oldHigh.HighBalanceThreshold != 200 || oldHigh.LowBalanceThreshold != 50 || oldHigh.SuperBalanceThreshold != 500 || oldHigh.LowBalanceRewardMultiplier != 1.2 {
		t.Fatalf("legacy high rule changed: %+v", oldHigh)
	}
	for _, tier := range oldHigh.Tiers {
		if tier.HighBalanceBombProbability == nil || *tier.HighBalanceBombProbability != 1000 {
			t.Fatalf("legacy high target lost for %s: %+v", tier.ID, tier)
		}
	}
}

func TestSlotBalanceThresholdsAndSwitches(t *testing.T) {
	c := DefaultSlotConfig()
	c.LowBalanceEnabled, c.HighBalanceEnabled, c.SuperBalanceEnabled = true, true, true
	c.LowBalanceThreshold, c.HighBalanceThreshold, c.SuperBalanceThreshold = 50, 200, 500
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		balance float64
		rule    string
		mult    float64
	}{
		{49.99, SlotBalanceRuleLow, 1.2},
		{50, SlotBalanceRuleBase, 1},
		{199.99, SlotBalanceRuleBase, 1},
		{200, SlotBalanceRuleBase, 1},
		{200.01, SlotBalanceRuleHigh, 1},
		{500, SlotBalanceRuleHigh, 1},
		{500.01, SlotBalanceRuleSuper, 1},
	} {
		got := c.ResolveSlotTier(c.Tiers[1], tc.balance)
		if got.BalanceRule != tc.rule || got.RewardMultiplier != tc.mult {
			t.Fatalf("balance %v: got rule %q multiplier %v, want %q %v", tc.balance, got.BalanceRule, got.RewardMultiplier, tc.rule, tc.mult)
		}
	}
	for i := range c.Tiers {
		c.Tiers[i].LowBalanceBombProbability = nil
		c.Tiers[i].LowBalanceBombRate = nil
		c.Tiers[i].HighBalanceBombProbability = nil
		c.Tiers[i].HighBalanceBombRate = nil
	}
	c.Tiers[1].HighBalanceBombProbability = new(int)
	c.Tiers[1].HighBalanceBombRate = new(float64)
	*c.Tiers[1].HighBalanceBombProbability = 100
	*c.Tiers[1].HighBalanceBombRate = 0
	if got := c.ResolveSlotTier(c.Tiers[1], 300); got.Tier.BombProbability() != 100 || got.Tier.BombRate != 0 {
		t.Fatalf("explicit high zero probability/rate not applied: %+v", got.Tier)
	}
	*c.Tiers[1].HighBalanceBombProbability = 1000
	*c.Tiers[1].HighBalanceBombRate = .4
	if got := c.ResolveSlotTier(c.Tiers[1], 600); got.Tier.BombProbability() != 1000 || got.Tier.BombRate != .4 {
		t.Fatalf("super did not inherit enabled high fields: %+v", got.Tier)
	}

	onlyHigh := DefaultSlotConfig()
	onlyHigh.HighBalanceEnabled = true
	if got := onlyHigh.ResolveSlotTier(onlyHigh.Tiers[1], 100); got.BalanceRule != SlotBalanceRuleBase {
		t.Fatalf("disabled low/super rule applied: %+v", got)
	}
	if got := onlyHigh.ResolveSlotTier(onlyHigh.Tiers[1], 201); got.BalanceRule != SlotBalanceRuleHigh {
		t.Fatalf("high-only switch did not apply: %+v", got)
	}
	onlySuper := DefaultSlotConfig()
	onlySuper.SuperBalanceEnabled = true
	onlySuper.SuperBalanceThreshold = .02
	if got := onlySuper.ResolveSlotTier(onlySuper.Tiers[1], .01); got.BalanceRule != SlotBalanceRuleBase {
		t.Fatalf("disabled low/high rule applied: %+v", got)
	}
	if got := onlySuper.ResolveSlotTier(onlySuper.Tiers[1], .03); got.BalanceRule != SlotBalanceRuleSuper || got.RewardMultiplier != 1 {
		t.Fatalf("super-only switch did not apply: %+v", got)
	}

	ordering := DefaultSlotConfig()
	ordering.LowBalanceEnabled, ordering.SuperBalanceEnabled = true, true
	ordering.LowBalanceThreshold, ordering.HighBalanceThreshold, ordering.SuperBalanceThreshold = 10, 1000, 50
	if err := ordering.Validate(); err != nil {
		t.Fatalf("disabled high threshold constrained enabled rules: %v", err)
	}
	ordering.HighBalanceEnabled = true
	if ordering.Validate() != ErrSlotConfig {
		t.Fatal("accepted out-of-order enabled thresholds")
	}
	for _, thresholds := range [][3]float64{{50, 200, 200}, {200, 100, 500}, {50, 500, 300}} {
		invalid := DefaultSlotConfig()
		invalid.LowBalanceEnabled, invalid.HighBalanceEnabled, invalid.SuperBalanceEnabled = true, true, true
		invalid.LowBalanceThreshold, invalid.HighBalanceThreshold, invalid.SuperBalanceThreshold = thresholds[0], thresholds[1], thresholds[2]
		if invalid.Validate() != ErrSlotConfig {
			t.Fatalf("accepted threshold order %v", thresholds)
		}
	}

	for _, threshold := range []float64{0, -.01, .001, .009, 50.001, 10000.01, math.NaN(), math.Inf(1), math.Inf(-1)} {
		invalid := DefaultSlotConfig()
		invalid.LowBalanceEnabled = true
		invalid.LowBalanceThreshold = threshold
		if invalid.Validate() != ErrSlotConfig {
			t.Fatalf("accepted enabled low threshold %v", threshold)
		}
	}
	edge := DefaultSlotConfig()
	edge.LowBalanceEnabled, edge.HighBalanceEnabled, edge.SuperBalanceEnabled = true, true, true
	edge.LowBalanceThreshold, edge.HighBalanceThreshold, edge.SuperBalanceThreshold = .01, 200, 10000
	if err := edge.Validate(); err != nil {
		t.Fatalf("rejected valid threshold edges: %v", err)
	}
	edge.LowBalanceEnabled = false
	edge.LowBalanceThreshold = 0
	if err := edge.Validate(); err != nil {
		t.Fatalf("disabled threshold 0 was rejected: %v", err)
	}
	edge.LowBalanceThreshold = math.NaN()
	if edge.Validate() != ErrSlotConfig {
		t.Fatal("accepted disabled NaN threshold")
	}
}

func TestSlotBalanceRuleValidationInheritanceAndConservation(t *testing.T) {
	c := DefaultSlotConfig()
	c.LowBalanceEnabled, c.HighBalanceEnabled, c.SuperBalanceEnabled = true, true, true
	c.LowBalanceThreshold, c.HighBalanceThreshold, c.SuperBalanceThreshold = 50, 200, 500
	tier := c.Tiers[1]
	lowProbability, lowRate := 0, 0.0
	highProbability, highRate := 800, .6
	superProbability := 0
	superRate := .7
	tier.LowBalanceBombProbability = &lowProbability
	tier.LowBalanceBombRate = &lowRate
	tier.HighBalanceBombProbability = &highProbability
	tier.HighBalanceBombRate = &highRate
	tier.SuperBalanceBombProbability = &superProbability
	tier.SuperBalanceBombRate = &superRate
	c.Tiers[1] = tier
	if err := c.Validate(); err != nil {
		t.Fatalf("zero odds and rates must be valid: %v", err)
	}

	low := c.ResolveSlotTier(tier, 40)
	if low.Tier.BombProbability() != 0 || low.Tier.BombRate != 0 {
		t.Fatalf("low zero rules: %+v", low.Tier)
	}
	high := c.ResolveSlotTier(tier, 300)
	if high.Tier.BombProbability() != 800 || high.Tier.BombRate != .6 {
		t.Fatalf("high rules: %+v", high.Tier)
	}
	super := c.ResolveSlotTier(tier, 600)
	if super.Tier.BombProbability() != 0 || super.Tier.BombRate != .7 {
		t.Fatalf("super explicit zero probability: %+v", super.Tier)
	}

	tier.SuperBalanceBombProbability = nil
	tier.SuperBalanceBombRate = nil
	super = c.ResolveSlotTier(tier, 600)
	if super.Tier.BombProbability() != 800 || super.Tier.BombRate != .6 {
		t.Fatalf("super did not inherit enabled high fields independently: %+v", super.Tier)
	}
	if super.BalanceRule != SlotBalanceRuleSuper || super.RewardMultiplier != 1 {
		t.Fatalf("super effective balance rule: %+v", super)
	}

	c.HighBalanceEnabled = false
	super = c.ResolveSlotTier(tier, 600)
	if super.Tier.BombProbability() != tier.BombProbability() || super.Tier.BombRate != tier.BombRate {
		t.Fatalf("super did not fall back to base when high was disabled: %+v", super.Tier)
	}

	c.HighBalanceEnabled = true
	tier.HighBalanceBombProbability = &highProbability
	tier.HighBalanceBombRate = &highRate
	tier.SuperBalanceBombProbability = &superProbability
	tier.SuperBalanceBombRate = nil
	tier.LowBalanceBombProbability = &lowProbability
	tier.LowBalanceBombRate = &lowRate
	for _, tc := range []struct {
		balance float64
		rule    string
		bomb    int
	}{
		{40, SlotBalanceRuleLow, 0},
		{300, SlotBalanceRuleHigh, 800},
		{600, SlotBalanceRuleSuper, 0},
	} {
		got := c.ResolveSlotTier(tier, tc.balance)
		baseMiss, baseBomb := tier.Outcomes[0].Probability, tier.BombProbability()
		wantMiss := baseMiss - (tc.bomb - baseBomb)
		if got.Tier.BombProbability() != tc.bomb || got.Tier.Outcomes[0].Probability != wantMiss {
			t.Fatalf("%s conservation: bomb=%d miss=%d want bomb=%d miss=%d", tc.rule, got.Tier.BombProbability(), got.Tier.Outcomes[0].Probability, tc.bomb, wantMiss)
		}
		total := 0
		for i, outcome := range got.Tier.Outcomes {
			total += outcome.Probability
			if i != 0 && i != len(got.Tier.Outcomes)-1 && outcome.Probability != tier.Outcomes[i].Probability {
				t.Fatalf("%s changed non-miss/bomb outcome %s: %d != %d", tc.rule, outcome.ID, outcome.Probability, tier.Outcomes[i].Probability)
			}
		}
		if total != 10000 {
			t.Fatalf("%s probability total %d", tc.rule, total)
		}
	}

	maximum := tier.Outcomes[0].Probability + tier.BombProbability()
	for _, target := range []int{-1, maximum + 1} {
		invalidTarget := target
		invalid := DefaultSlotConfig()
		invalid.HighBalanceEnabled = true
		invalid.Tiers[1].HighBalanceBombProbability = &invalidTarget
		if invalid.Validate() != ErrSlotConfig {
			t.Fatalf("accepted bomb target %d outside 0..%d", target, maximum)
		}
	}
	validTarget := maximum
	for _, setter := range []func(*SlotConfig, *int){
		func(c *SlotConfig, p *int) { c.LowBalanceEnabled = true; c.Tiers[1].LowBalanceBombProbability = p },
		func(c *SlotConfig, p *int) { c.HighBalanceEnabled = true; c.Tiers[1].HighBalanceBombProbability = p },
		func(c *SlotConfig, p *int) { c.SuperBalanceEnabled = true; c.Tiers[1].SuperBalanceBombProbability = p },
	} {
		valid := DefaultSlotConfig()
		setter(&valid, &validTarget)
		if valid.Validate() != nil {
			t.Fatalf("rejected maximum target %d", validTarget)
		}
	}
	for _, rate := range []float64{-.01, 1.01, math.NaN(), math.Inf(1)} {
		invalid := DefaultSlotConfig()
		invalidRate := rate
		invalid.Tiers[1].LowBalanceBombRate = &invalidRate
		if invalid.Validate() != ErrSlotConfig {
			t.Fatalf("accepted bomb rate %v", rate)
		}
		invalid = DefaultSlotConfig()
		invalid.Tiers[1].HighBalanceBombRate = &invalidRate
		if invalid.Validate() != ErrSlotConfig {
			t.Fatalf("accepted high bomb rate %v", rate)
		}
		invalid = DefaultSlotConfig()
		invalid.Tiers[1].SuperBalanceBombRate = &invalidRate
		if invalid.Validate() != ErrSlotConfig {
			t.Fatalf("accepted super bomb rate %v", rate)
		}
		invalid = DefaultSlotConfig()
		invalid.Tiers[1].BombRate = rate
		if invalid.Validate() != ErrSlotConfig {
			t.Fatalf("accepted base bomb rate %v", rate)
		}
	}
	for _, multiplier := range []float64{-.01, .99, 10.01, 1.001, math.NaN(), math.Inf(1)} {
		invalid := DefaultSlotConfig()
		invalid.LowBalanceRewardMultiplier = multiplier
		if invalid.Validate() != ErrSlotConfig {
			t.Fatalf("accepted low reward multiplier %v", multiplier)
		}
	}
}

func TestSlotBombProbabilityValidationRespectsRuleSwitch(t *testing.T) {
	aboveMaximum := 9000
	for _, rule := range []string{SlotBalanceRuleLow, SlotBalanceRuleHigh, SlotBalanceRuleSuper} {
		t.Run(rule, func(t *testing.T) {
			c := DefaultSlotConfig()
			switch rule {
			case SlotBalanceRuleLow:
				c.Tiers[1].LowBalanceBombProbability = &aboveMaximum
			case SlotBalanceRuleHigh:
				c.Tiers[1].HighBalanceBombProbability = &aboveMaximum
			case SlotBalanceRuleSuper:
				c.Tiers[1].SuperBalanceBombProbability = &aboveMaximum
			}
			if err := c.Validate(); err != nil {
				t.Fatalf("disabled %s rule should allow a saved valid percentage above the active pool: %v", rule, err)
			}
			switch rule {
			case SlotBalanceRuleLow:
				c.LowBalanceEnabled = true
			case SlotBalanceRuleHigh:
				c.HighBalanceEnabled = true
			case SlotBalanceRuleSuper:
				c.SuperBalanceEnabled = true
			}
			if c.Validate() != ErrSlotConfig {
				t.Fatalf("enabled %s rule accepted a percentage above its active miss+bomb cap", rule)
			}
		})
	}

	for _, value := range []int{-1, 10001} {
		c := DefaultSlotConfig()
		outOfRange := value
		c.Tiers[1].LowBalanceBombProbability = &outOfRange
		c.Tiers[1].HighBalanceBombProbability = &outOfRange
		c.Tiers[1].SuperBalanceBombProbability = &outOfRange
		if c.Validate() != ErrSlotConfig {
			t.Fatalf("accepted disabled bomb target %d outside 0..10000", value)
		}
	}

	disabled := DefaultSlotConfig()
	legacyTarget := 9000
	legacyRate := .8
	disabled.Tiers[1].HighBalanceBombProbability = &legacyTarget
	disabled.Tiers[1].HighBalanceBombRate = &legacyRate
	if err := disabled.Validate(); err != nil {
		t.Fatalf("disabled rules rejected valid percentages/rates: %v", err)
	}
	disabled.SuperBalanceEnabled = true
	disabled.SuperBalanceThreshold = 500
	if err := disabled.Validate(); err != nil {
		t.Fatalf("super-only rule rejected legacy disabled high values: %v", err)
	}
	got := disabled.ResolveSlotTier(disabled.Tiers[1], 600)
	if got.Tier.BombProbability() != disabled.Tiers[1].BombProbability() || got.Tier.BombRate != disabled.Tiers[1].BombRate {
		t.Fatalf("super rule must use base when high is disabled: %+v", got.Tier)
	}

	inherited := DefaultSlotConfig()
	inherited.HighBalanceEnabled, inherited.SuperBalanceEnabled = true, true
	inherited.HighBalanceThreshold, inherited.SuperBalanceThreshold = 200, 500
	highTarget, highRate := 2000, .4
	inherited.Tiers[1].HighBalanceBombProbability = &highTarget
	inherited.Tiers[1].HighBalanceBombRate = &highRate
	if err := inherited.Validate(); err != nil {
		t.Fatalf("enabled high rule rejected target within cap: %v", err)
	}
	got = inherited.ResolveSlotTier(inherited.Tiers[1], 600)
	if got.Tier.BombProbability() != highTarget || got.Tier.BombRate != highRate {
		t.Fatalf("super rule must inherit enabled high fields: %+v", got.Tier)
	}
	highTarget = 9000
	if inherited.Validate() != ErrSlotConfig {
		t.Fatal("enabled high rule accepted target above its active miss+bomb cap")
	}
}

func TestSlotLowBalanceRewardsFirstGuaranteeAndIsolation(t *testing.T) {
	c := DefaultSlotConfig()
	c.LowBalanceEnabled = true
	c.LowBalanceThreshold = 50
	c.LowBalanceRewardMultiplier = 1.25
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}

	normal := c.ResolveSlotTier(c.Tiers[1], 40)
	if normal.BalanceRule != SlotBalanceRuleLow || normal.RewardMultiplier != 1.25 {
		t.Fatalf("normal low tier: %+v", normal)
	}
	rewards := []struct {
		roll   int
		reward float64
	}{
		{8000, 12.5},
		{9250, 18.75},
		{9725, 31.25},
		{9875, 62.5},
	}
	for i, tc := range rewards {
		got := SlotResult(normal.Tier, tc.roll, 1, 2, 40)
		if got.Outcome != []string{"small", "medium", "large", "jackpot"}[i] || got.Reward != tc.reward || got.Principal != 0 {
			t.Fatalf("roll %d: %+v want reward %v", tc.roll, got, tc.reward)
		}
		if i == 0 && (got.Streak != 3 || got.StreakBonus != 5) {
			t.Fatalf("streak bonus changed under low balance: %+v", got)
		}
	}
	mini := SlotResult(normal.Tier, 5000, 1, 2, 40)
	if mini.Outcome != "mini" || mini.Principal != 0 || mini.Reward != 6.25 || mini.Streak != 2 || mini.StreakBonus != 0 || mini.Status != "pending" {
		t.Fatalf("mini changed unexpectedly under low balance: %+v", mini)
	}
	baseMini := SlotResult(c.Tiers[1], 5000, 1, 2, 40)
	if baseMini.Outcome != "mini" || baseMini.Principal != 0 || baseMini.Reward != 5 || baseMini.Streak != 2 || baseMini.StreakBonus != 0 || baseMini.Status != "pending" {
		t.Fatalf("base mini unexpected: %+v", baseMini)
	}

	free := c.ResolveSlotTier(c.Tiers[0], 40)
	if free.Tier.FirstReward != .63 || free.Tier.Outcomes[1].Reward != .63 || free.Tier.Outcomes[2].Reward != 3.13 || free.Tier.Outcomes[3].Reward != 12.5 || free.Tier.Outcomes[4].Reward != 62.5 {
		t.Fatalf("free low rewards: %+v", free.Tier)
	}
	for _, roll := range []int{0, 9999} {
		got := SlotResult(free.Tier, roll, 0, 2, 40)
		if got.Outcome != "guaranteed" || got.Reward != .63 || got.Streak != 3 || got.StreakBonus != 1 || got.Status != "pending" {
			t.Fatalf("low first guarantee: %+v", got)
		}
	}
	originalReward := c.Tiers[0].Outcomes[1].Reward
	originalBonus := c.Tiers[0].StreakBonuses[0]
	free.Tier.Outcomes[1].Reward = 999
	free.Tier.StreakBonuses[0] = 999
	if c.Tiers[0].Outcomes[1].Reward != originalReward || c.Tiers[0].StreakBonuses[0] != originalBonus {
		t.Fatal("resolved tier mutated the configured base slices")
	}
	if slotRewardWithMultiplier(.5, 1.25) != .63 || slotRewardWithMultiplier(.01, 1.01) != .01 || slotRewardWithMultiplier(1, 1.5) != 1.5 {
		t.Fatal("reward multiplier did not round to cents")
	}
}

func TestSlotLowBalanceJackpotInterval(t *testing.T) {
	c := DefaultSlotConfig()
	c.LowBalanceEnabled = true
	c.LowBalanceThreshold = 50
	c.LowBalanceRewardMultiplier = 1.25
	normal := c.ResolveSlotTier(c.Tiers[1], 40)
	for roll := 9850; roll <= 9899; roll++ {
		got := SlotResult(normal.Tier, roll, 1, 2, 40)
		if got.Outcome != "jackpot" || got.Reward != 62.5 {
			t.Fatalf("roll %d: got outcome %q reward %v, want jackpot 62.5", roll, got.Outcome, got.Reward)
		}
	}
	for _, roll := range []int{9849, 9900} {
		got := SlotResult(normal.Tier, roll, 1, 2, 40)
		if got.Outcome == "jackpot" {
			t.Fatalf("roll %d unexpectedly treated as jackpot: %+v", roll, got)
		}
	}
	if bomb := SlotResult(normal.Tier, 9925, 1, 2, 40); bomb.Outcome != "bomb" || bomb.Reward != 0 {
		t.Fatalf("roll 9925 must be bomb, got %+v", bomb)
	}
}

func assertNoForbiddenSlotJSONKeys(t *testing.T, data []byte) {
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
					t.Fatalf("unexpected secret key %q in player JSON: %s", k, string(data))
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
		t.Fatalf("unmarshal player JSON: %v", err)
	}
	walk(parsed)
}

func TestSlotStatusJSONHidesProbabilitiesAndBalanceRules(t *testing.T) {
	c := DefaultSlotConfig()
	c.LowBalanceEnabled, c.HighBalanceEnabled, c.SuperBalanceEnabled = true, true, true
	c.LowBalanceThreshold, c.HighBalanceThreshold, c.SuperBalanceThreshold = 50, 200, 500
	c.LowBalanceRewardMultiplier = 1.25
	zero := 0
	highProb, superProb := 800, 1200
	lowRate, highRate, superRate := .01, .2, .4
	c.Tiers[0].LowBalanceBombProbability = &zero
	c.Tiers[0].LowBalanceBombRate = &lowRate
	c.Tiers[1].HighBalanceBombProbability = &highProb
	c.Tiers[1].HighBalanceBombRate = &highRate
	c.Tiers[2].SuperBalanceBombProbability = &superProb
	c.Tiers[2].SuperBalanceBombRate = &superRate

	status := SlotStatus{
		Enabled:  c.Enabled,
		Today:    "2026-12-22",
		Timezone: "Asia/Shanghai",
		Balance:  40,
		TodayNet: 1.5,
		Tiers:    make([]SlotTierStatus, 0, len(c.Tiers)),
		Records:  []SlotRound{},
	}
	for _, tier := range c.Tiers {
		effective := c.ResolveSlotTier(tier, status.Balance)
		outcomes := make([]SlotPlayerOutcome, len(effective.Tier.Outcomes))
		for i, o := range effective.Tier.Outcomes {
			outcomes[i] = SlotPlayerOutcome{ID: o.ID, Kind: o.Kind, Reward: o.Reward}
		}
		status.Tiers = append(status.Tiers, SlotTierStatus{
			ID:            effective.Tier.ID,
			Cost:          effective.Tier.Cost,
			DailyLimit:    effective.Tier.DailyLimit,
			BombRate:      effective.Tier.BombRate,
			FirstReward:   effective.Tier.FirstReward,
			StreakBonuses: effective.Tier.StreakBonuses,
			Outcomes:      outcomes,
			Remaining:     tier.DailyLimit,
			MaxBomb:       SlotMaxBomb(effective.Tier, status.Balance),
		})
	}
	data, err := json.Marshal(status)
	if err != nil {
		t.Fatal(err)
	}
	assertNoForbiddenSlotJSONKeys(t, data)
	if len(status.Tiers[0].Outcomes) != len(c.Tiers[0].Outcomes) {
		t.Fatalf("zero-probability tier omitted outcomes: got %d want %d", len(status.Tiers[0].Outcomes), len(c.Tiers[0].Outcomes))
	}
}

func TestSlotSpinIgnoresLegacyProbingFieldsAndResolvesEffectiveTier(t *testing.T) {
	c := DefaultSlotConfig()
	c.LowBalanceEnabled, c.HighBalanceEnabled, c.SuperBalanceEnabled = true, true, true
	c.LowBalanceThreshold, c.HighBalanceThreshold, c.SuperBalanceThreshold = 50, 200, 500
	c.LowBalanceRewardMultiplier = 1.2
	tier := c.Tiers[1]
	lowProb, highProb, superProb := 50, 1600, 2400
	lowRate, highRate, superRate := .1, .5, .6
	tier.LowBalanceBombProbability = &lowProb
	tier.LowBalanceBombRate = &lowRate
	tier.HighBalanceBombProbability = &highProb
	tier.HighBalanceBombRate = &highRate
	tier.SuperBalanceBombProbability = &superProb
	tier.SuperBalanceBombRate = &superRate

	var reqWithProbe SlotSpinRequest
	payload := `{"tier":"normal","request_id":"11111111-1111-1111-1111-111111111111","expected_bomb_probability":9999,"expected_rules_key":"stale-or-probed-key"}`
	if err := json.Unmarshal([]byte(payload), &reqWithProbe); err != nil {
		t.Fatalf("unmarshal request with legacy probing fields: %v", err)
	}
	if reqWithProbe.Tier != "normal" || reqWithProbe.RequestID != "11111111-1111-1111-1111-111111111111" {
		t.Fatalf("unexpected decoded request: %+v", reqWithProbe)
	}

	for _, tc := range []struct {
		balance  float64
		rule     string
		bombProb int
		bombRate float64
		mult     float64
	}{
		{40, SlotBalanceRuleLow, 50, .1, 1.2},
		{100, SlotBalanceRuleBase, 100, .03, 1},
		{300, SlotBalanceRuleHigh, 1600, .5, 1},
		{600, SlotBalanceRuleSuper, 2400, .6, 1},
	} {
		for _, req := range []SlotSpinRequest{reqWithProbe, {Tier: "normal", RequestID: "22222222-2222-2222-2222-222222222222"}} {
			got, err := c.SpinTierForBalance(tier, tc.balance, req)
			if err != nil {
				t.Fatalf("balance %v unexpectedly rejected: %v", tc.balance, err)
			}
			if got.BalanceRule != tc.rule || got.Tier.BombProbability() != tc.bombProb || got.Tier.BombRate != tc.bombRate || got.RewardMultiplier != tc.mult {
				t.Fatalf("balance %v: got %+v", tc.balance, got)
			}
		}
	}
}

func TestSlotLegacyProductionRefundJSONMigrationAndValidation(t *testing.T) {
	// Exact production slot_settings.config structure with legacy "refund" + net win rewards.
	prodJSON := `{
		"enabled": true,
		"high_balance_enabled": true,
		"high_balance_threshold": 200,
		"low_balance_enabled": true,
		"low_balance_threshold": 50,
		"super_balance_enabled": true,
		"super_balance_threshold": 500,
		"low_balance_reward_multiplier": 1.2,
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
				"daily_limit": 5,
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

	var cfg SlotConfig
	if err := json.Unmarshal([]byte(prodJSON), &cfg); err != nil {
		t.Fatalf("unmarshal production legacy JSON: %v", err)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("migrated production JSON failed validation: %v", err)
	}

	wantFree := []SlotOutcome{
		{"miss", "miss", 5700, 0},
		{"small", "win", 3000, 0.5},
		{"medium", "win", 800, 2.5},
		{"large", "win", 150, 10},
		{"jackpot", "win", 50, 50},
		{"bomb", "bomb", 300, 0},
	}
	wantNormal := []SlotOutcome{
		{"miss", "miss", 4500, 0},
		{"mini", "win", 3200, 5},
		{"small", "win", 1500, 12.5},
		{"medium", "win", 500, 20},
		{"large", "win", 150, 35},
		{"jackpot", "win", 50, 95},
		{"bomb", "bomb", 100, 0},
	}
	wantPremium := []SlotOutcome{
		{"miss", "miss", 4500, 0},
		{"mini", "win", 3200, 20},
		{"small", "win", 1500, 50},
		{"medium", "win", 500, 80},
		{"large", "win", 150, 140},
		{"jackpot", "win", 50, 380},
		{"bomb", "bomb", 100, 0},
	}
	for tierIdx, want := range [][]SlotOutcome{wantFree, wantNormal, wantPremium} {
		got := cfg.Tiers[tierIdx].Outcomes
		if len(got) != len(want) {
			t.Fatalf("tier %d outcome len = %d, want %d", tierIdx, len(got), len(want))
		}
		for j := range want {
			if got[j] != want[j] {
				t.Fatalf("tier %d outcome[%d] = %+v, want %+v", tierIdx, j, got[j], want[j])
			}
		}
	}

	// Idempotent: re-marshaling and re-unmarshaling must NOT add cost again.
	remarshaled, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var again SlotConfig
	if err := json.Unmarshal(remarshaled, &again); err != nil {
		t.Fatal(err)
	}
	if err := again.Validate(); err != nil {
		t.Fatal(err)
	}
	for tierIdx, want := range [][]SlotOutcome{wantFree, wantNormal, wantPremium} {
		for j := range want {
			if again.Tiers[tierIdx].Outcomes[j] != want[j] {
				t.Fatalf("idempotency failed tier %d outcome[%d] = %+v, want %+v", tierIdx, j, again.Tiers[tierIdx].Outcomes[j], want[j])
			}
		}
	}

	// Direct Validate() must reject "refund" IDs or kinds and non-positive mini rewards.
	badID := DefaultSlotConfig()
	badID.Tiers[1].Outcomes[1] = SlotOutcome{ID: "refund", Kind: "refund", Probability: 3000, Reward: 0}
	if badID.Validate() != ErrSlotConfig {
		t.Fatal("Validate accepted legacy refund outcome on struct")
	}

	badKind := DefaultSlotConfig()
	badKind.Tiers[1].Outcomes[1] = SlotOutcome{ID: "mini", Kind: "refund", Probability: 3000, Reward: 0}
	if badKind.Validate() != ErrSlotConfig {
		t.Fatal("Validate accepted refund kind on mini outcome")
	}

	zeroMini := DefaultSlotConfig()
	zeroMini.Tiers[1].Outcomes[1].Reward = 0
	if zeroMini.Validate() != ErrSlotConfig {
		t.Fatal("Validate accepted zero reward on mini outcome")
	}

	freeMini := DefaultSlotConfig()
	freeMini.Tiers[0].Outcomes = append([]SlotOutcome{
		{"miss", "miss", 2700, 0},
		{"mini", "win", 3000, 0.5},
	}, freeMini.Tiers[0].Outcomes[1:]...)
	if freeMini.Validate() != ErrSlotConfig {
		t.Fatal("Validate accepted mini outcome on free tier")
	}
}
