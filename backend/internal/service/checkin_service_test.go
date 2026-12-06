package service

import (
	"math"
	"testing"
	"time"
)

func TestCheckinDateUsesOneResetBoundary(t *testing.T) {
	before := time.Date(2026, 12, 6, 15, 59, 59, 0, time.UTC)
	if got := checkinDate(before); got != "2026-12-06" {
		t.Fatal(got)
	}
	if got := checkinDate(before.Add(time.Second)); got != "2026-12-07" {
		t.Fatal(got)
	}
	// Changing the same instant to a client's timezone must not change the claim day.
	if got := checkinDate(before.In(time.FixedZone("client", -12*3600))); got != "2026-12-06" {
		t.Fatal(got)
	}
}
func TestCheckinConfigRejectsUnsafeRanges(t *testing.T) {
	valid := CheckinConfig{Enabled: true, LuckEnabled: true, MinReward: .01, MaxReward: .5, MinMultiplier: .1, MaxMultiplier: 1.7}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*CheckinConfig){
		func(c *CheckinConfig) { c.MaxReward = .001 }, func(c *CheckinConfig) { c.MinReward = -1 },
		func(c *CheckinConfig) { c.MaxReward = 100.01 }, func(c *CheckinConfig) { c.MaxMultiplier = 10.01 },
		func(c *CheckinConfig) { c.MinMultiplier = 2 }, func(c *CheckinConfig) { c.MinMultiplier = math.NaN() },
		func(c *CheckinConfig) { c.MaxReward = math.Inf(1) },
	} {
		c := valid
		change(&c)
		if c.Validate() == nil {
			t.Fatalf("accepted invalid config: %+v", c)
		}
	}
}
