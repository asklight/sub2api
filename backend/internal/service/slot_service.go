package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"math"
	"math/big"
	"slices"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrSlotConfig      = infraerrors.BadRequest("SLOT_INVALID_CONFIG", "Invalid slot machine settings")
	ErrSlotDisabled    = infraerrors.Forbidden("SLOT_DISABLED", "The slot machine is disabled")
	ErrSlotLimit       = infraerrors.Conflict("SLOT_DAILY_LIMIT", "No plays remaining in this tier today")
	ErrSlotPending     = infraerrors.Conflict("SLOT_PENDING_REWARD", "Please collect your pending reward first")
	ErrSlotBalance     = infraerrors.BadRequest("SLOT_INSUFFICIENT_BALANCE", "Insufficient available balance")
	ErrSlotRequest     = infraerrors.BadRequest("SLOT_INVALID_REQUEST", "Invalid slot machine request")
	ErrSlotOddsChanged = infraerrors.Conflict("SLOT_ODDS_CHANGED", "Bomb probability changed. Review the updated odds and try again.")
	ErrSlotNotFound    = infraerrors.NotFound("SLOT_NOT_FOUND", "Round not found")
)

type SlotOutcome struct {
	ID          string  `json:"id"`
	Kind        string  `json:"kind"`
	Probability int     `json:"probability"` // Basis points, total 10,000.
	Reward      float64 `json:"reward"`      // Net prize; the paid stake is returned separately.
}
type SlotTier struct {
	ID                          string        `json:"id"`
	Cost                        float64       `json:"cost"`
	DailyLimit                  int           `json:"daily_limit"`
	BombRate                    float64       `json:"bomb_rate"`
	LowBalanceBombProbability   *int          `json:"low_balance_bomb_probability,omitempty"`
	HighBalanceBombProbability  *int          `json:"high_balance_bomb_probability,omitempty"` // Basis points. Nil keeps the standard pool.
	SuperBalanceBombProbability *int          `json:"super_balance_bomb_probability,omitempty"`
	LowBalanceBombRate          *float64      `json:"low_balance_bomb_rate,omitempty"`
	HighBalanceBombRate         *float64      `json:"high_balance_bomb_rate,omitempty"`
	SuperBalanceBombRate        *float64      `json:"super_balance_bomb_rate,omitempty"`
	FirstReward                 float64       `json:"first_reward"`
	StreakBonuses               []float64     `json:"streak_bonuses"` // At 3, 5 and 7 wins.
	Outcomes                    []SlotOutcome `json:"outcomes"`
}
type SlotConfig struct {
	Enabled                    bool       `json:"enabled"`
	HighBalanceEnabled         bool       `json:"high_balance_enabled"`
	HighBalanceThreshold       float64    `json:"high_balance_threshold"`
	LowBalanceEnabled          bool       `json:"low_balance_enabled"`
	LowBalanceThreshold        float64    `json:"low_balance_threshold"`
	SuperBalanceEnabled        bool       `json:"super_balance_enabled"`
	SuperBalanceThreshold      float64    `json:"super_balance_threshold"`
	LowBalanceRewardMultiplier float64    `json:"low_balance_reward_multiplier"`
	Tiers                      []SlotTier `json:"tiers"`
}

const (
	DefaultSlotBalanceThreshold           = 200
	defaultSlotLowBalanceThreshold        = 50
	defaultSlotSuperBalanceThreshold      = 500
	defaultSlotLowBalanceRewardMultiplier = 1.2
)

const (
	SlotBalanceRuleBase  = "base"
	SlotBalanceRuleLow   = "low"
	SlotBalanceRuleHigh  = "high"
	SlotBalanceRuleSuper = "super"
)

type SlotBalanceRule struct {
	ID               string  `json:"id"`
	Threshold        float64 `json:"threshold"`
	BombProbability  int     `json:"bomb_probability"`
	BombRate         float64 `json:"bomb_rate"`
	RewardMultiplier float64 `json:"reward_multiplier"`
}

type SlotEffectiveTier struct {
	Tier             SlotTier
	BalanceRule      string
	RewardMultiplier float64
	RulesKey         string
	BalanceRules     []SlotBalanceRule
}

func defaultSlotConfigScalars() SlotConfig {
	return SlotConfig{
		HighBalanceThreshold:       DefaultSlotBalanceThreshold,
		LowBalanceThreshold:        defaultSlotLowBalanceThreshold,
		SuperBalanceThreshold:      defaultSlotSuperBalanceThreshold,
		LowBalanceRewardMultiplier: defaultSlotLowBalanceRewardMultiplier,
	}
}

// UnmarshalJSON fills the balance-rule defaults before decoding legacy settings.
func (c *SlotConfig) UnmarshalJSON(data []byte) error {
	type slotConfigJSON SlotConfig
	decoded := slotConfigJSON(defaultSlotConfigScalars())
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*c = SlotConfig(decoded)
	return nil
}

func DefaultSlotConfig() SlotConfig {
	paid := func(cost float64) []SlotOutcome {
		return []SlotOutcome{
			{"miss", "miss", 4700, 0}, {"refund", "refund", 3000, 0},
			{"small", "win", 1500, cost}, {"medium", "win", 500, 2 * cost},
			{"large", "win", 150, 4 * cost}, {"jackpot", "win", 50, 9 * cost}, {"bomb", "bomb", 100, 0},
		}
	}
	c := defaultSlotConfigScalars()
	c.Enabled = true
	c.Tiers = []SlotTier{
		{ID: "free", DailyLimit: 20, BombRate: .02, FirstReward: .5, StreakBonuses: []float64{1, 2.5, 10}, Outcomes: []SlotOutcome{
			{"miss", "miss", 5700, 0}, {"small", "win", 3000, .5}, {"medium", "win", 800, 2.5}, {"large", "win", 150, 10}, {"jackpot", "win", 50, 50}, {"bomb", "bomb", 300, 0},
		}},
		{ID: "normal", Cost: 5, DailyLimit: 5, BombRate: .03, StreakBonuses: []float64{5, 15, 50}, Outcomes: paid(5)},
		{ID: "premium", Cost: 20, DailyLimit: 20, BombRate: .05, StreakBonuses: []float64{20, 60, 200}, Outcomes: paid(20)},
	}
	return c
}

func validSlotMoney(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= 10000 && math.Abs(v*100-math.Round(v*100)) < .000001
}
func validSlotRate(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= 1
}
func validSlotMultiplier(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 1 && v <= 10 && math.Abs(v*100-math.Round(v*100)) < .000001
}
func validSlotThreshold(v float64, enabled bool) bool {
	return validSlotMoney(v) && (!enabled || v >= .01)
}
func validSlotBombTarget(t SlotTier, target *int, enabled bool) bool {
	if target == nil {
		return true
	}
	if *target < 0 || *target > 10000 {
		return false
	}
	return !enabled || *target <= t.Outcomes[0].Probability+t.BombProbability()
}
func (c SlotConfig) Validate() error {
	if len(c.Tiers) != 3 ||
		!validSlotThreshold(c.HighBalanceThreshold, c.HighBalanceEnabled) ||
		!validSlotThreshold(c.LowBalanceThreshold, c.LowBalanceEnabled) ||
		!validSlotThreshold(c.SuperBalanceThreshold, c.SuperBalanceEnabled) ||
		!validSlotMultiplier(c.LowBalanceRewardMultiplier) {
		return ErrSlotConfig
	}
	enabledThresholds := make([]float64, 0, 3)
	if c.LowBalanceEnabled {
		enabledThresholds = append(enabledThresholds, c.LowBalanceThreshold)
	}
	if c.HighBalanceEnabled {
		enabledThresholds = append(enabledThresholds, c.HighBalanceThreshold)
	}
	if c.SuperBalanceEnabled {
		enabledThresholds = append(enabledThresholds, c.SuperBalanceThreshold)
	}
	for i := 1; i < len(enabledThresholds); i++ {
		if enabledThresholds[i-1] >= enabledThresholds[i] {
			return ErrSlotConfig
		}
	}
	for i, id := range []string{"free", "normal", "premium"} {
		t := c.Tiers[i]
		if t.ID != id || t.DailyLimit < 1 || t.DailyLimit > 100 || !validSlotMoney(t.Cost) || (i == 0 && t.Cost != 0) || (i > 0 && t.Cost < .01) || !validSlotMoney(t.FirstReward) || (i == 0 && t.FirstReward < .01) || (i > 0 && t.FirstReward != 0) || math.IsNaN(t.BombRate) || math.IsInf(t.BombRate, 0) || t.BombRate < 0 || t.BombRate > 1 || len(t.StreakBonuses) != 3 {
			return ErrSlotConfig
		}
		for _, b := range t.StreakBonuses {
			if !validSlotMoney(b) {
				return ErrSlotConfig
			}
		}
		expected := []string{"miss", "small", "medium", "large", "jackpot", "bomb"}
		if i > 0 {
			expected = []string{"miss", "refund", "small", "medium", "large", "jackpot", "bomb"}
		}
		if len(t.Outcomes) != len(expected) {
			return ErrSlotConfig
		}
		total := 0
		for j, o := range t.Outcomes {
			kind := "win"
			if o.ID == "miss" || o.ID == "bomb" || o.ID == "refund" {
				kind = o.ID
			}
			if o.ID != expected[j] || o.Kind != kind || o.Probability < 0 || o.Probability > 10000 || !validSlotMoney(o.Reward) || (kind != "win" && o.Reward != 0) || (kind == "win" && o.Reward <= 0) {
				return ErrSlotConfig
			}
			total += o.Probability
		}
		if total != 10000 {
			return ErrSlotConfig
		}
		if !validSlotBombTarget(t, t.LowBalanceBombProbability, c.LowBalanceEnabled) ||
			!validSlotBombTarget(t, t.HighBalanceBombProbability, c.HighBalanceEnabled) ||
			!validSlotBombTarget(t, t.SuperBalanceBombProbability, c.SuperBalanceEnabled) {
			return ErrSlotConfig
		}
		if !validSlotPointerRate(t.LowBalanceBombRate) ||
			!validSlotPointerRate(t.HighBalanceBombRate) ||
			!validSlotPointerRate(t.SuperBalanceBombRate) {
			return ErrSlotConfig
		}
	}
	return nil
}

func validSlotPointerRate(v *float64) bool {
	return v == nil || validSlotRate(*v)
}

// Validate fixes the first and last outcomes to miss and bomb for every tier.
func (t SlotTier) BombProbability() int {
	return t.Outcomes[len(t.Outcomes)-1].Probability
}

func (c SlotConfig) slotBalanceOdds(t SlotTier, rule string) (int, float64) {
	probability, rate := t.BombProbability(), t.BombRate
	switch rule {
	case SlotBalanceRuleLow:
		if t.LowBalanceBombProbability != nil {
			probability = *t.LowBalanceBombProbability
		}
		if t.LowBalanceBombRate != nil {
			rate = *t.LowBalanceBombRate
		}
	case SlotBalanceRuleHigh:
		if t.HighBalanceBombProbability != nil {
			probability = *t.HighBalanceBombProbability
		}
		if t.HighBalanceBombRate != nil {
			rate = *t.HighBalanceBombRate
		}
	case SlotBalanceRuleSuper:
		if t.SuperBalanceBombProbability != nil {
			probability = *t.SuperBalanceBombProbability
		} else if c.HighBalanceEnabled && t.HighBalanceBombProbability != nil {
			probability = *t.HighBalanceBombProbability
		}
		if t.SuperBalanceBombRate != nil {
			rate = *t.SuperBalanceBombRate
		} else if c.HighBalanceEnabled && t.HighBalanceBombRate != nil {
			rate = *t.HighBalanceBombRate
		}
	}
	return probability, rate
}

func (c SlotConfig) slotBalanceRulesForTier(t SlotTier) []SlotBalanceRule {
	rules := make([]SlotBalanceRule, 0, 3)
	if c.LowBalanceEnabled {
		probability, rate := c.slotBalanceOdds(t, SlotBalanceRuleLow)
		rules = append(rules, SlotBalanceRule{
			ID: SlotBalanceRuleLow, Threshold: c.LowBalanceThreshold, BombProbability: probability,
			BombRate: rate, RewardMultiplier: c.LowBalanceRewardMultiplier,
		})
	}
	if c.HighBalanceEnabled {
		probability, rate := c.slotBalanceOdds(t, SlotBalanceRuleHigh)
		rules = append(rules, SlotBalanceRule{
			ID: SlotBalanceRuleHigh, Threshold: c.HighBalanceThreshold, BombProbability: probability,
			BombRate: rate, RewardMultiplier: 1,
		})
	}
	if c.SuperBalanceEnabled {
		probability, rate := c.slotBalanceOdds(t, SlotBalanceRuleSuper)
		rules = append(rules, SlotBalanceRule{
			ID: SlotBalanceRuleSuper, Threshold: c.SuperBalanceThreshold, BombProbability: probability,
			BombRate: rate, RewardMultiplier: 1,
		})
	}
	return rules
}

func slotRewardWithMultiplier(reward, multiplier float64) float64 {
	if multiplier == 1 || reward == 0 {
		return reward
	}
	rewardCents := int64(math.Round(reward * 100))
	multiplierHundredths := int64(math.Round(multiplier * 100))
	roundedCents := (rewardCents*multiplierHundredths + 50) / 100
	return float64(roundedCents) / 100
}

func slotRulesKey(t SlotTier, balanceRule string, rewardMultiplier float64) string {
	payload := struct {
		Tier             string        `json:"tier"`
		Cost             float64       `json:"cost"`
		BombRate         float64       `json:"bomb_rate"`
		FirstReward      float64       `json:"first_reward"`
		StreakBonuses    []float64     `json:"streak_bonuses"`
		Outcomes         []SlotOutcome `json:"outcomes"`
		BalanceRule      string        `json:"balance_rule"`
		RewardMultiplier float64       `json:"reward_multiplier"`
	}{
		Tier: t.ID, Cost: t.Cost, BombRate: t.BombRate, FirstReward: t.FirstReward,
		StreakBonuses: t.StreakBonuses, Outcomes: t.Outcomes,
		BalanceRule: balanceRule, RewardMultiplier: rewardMultiplier,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// ResolveSlotTier uses the pre-entry balance. Only misses can become bombs.
// Keep the configured pool intact for other users and for subsequent rounds.
func (c SlotConfig) ResolveSlotTier(t SlotTier, balance float64) SlotEffectiveTier {
	rule, multiplier := SlotBalanceRuleBase, 1.0
	switch {
	case c.SuperBalanceEnabled && balance > c.SuperBalanceThreshold:
		rule = SlotBalanceRuleSuper
	case c.HighBalanceEnabled && balance > c.HighBalanceThreshold:
		rule = SlotBalanceRuleHigh
	case c.LowBalanceEnabled && balance < c.LowBalanceThreshold:
		rule = SlotBalanceRuleLow
		multiplier = c.LowBalanceRewardMultiplier
	}
	baseProbability := t.BombProbability()
	probability, rate := c.slotBalanceOdds(t, rule)
	effective := t
	effective.Outcomes = slices.Clone(t.Outcomes)
	effective.StreakBonuses = slices.Clone(t.StreakBonuses)
	if probability != baseProbability {
		extra := probability - baseProbability
		effective.Outcomes[0].Probability -= extra
		effective.Outcomes[len(effective.Outcomes)-1].Probability += extra
	}
	effective.BombRate = rate
	if rule == SlotBalanceRuleLow {
		for i := range effective.Outcomes {
			if effective.Outcomes[i].Kind == "win" {
				effective.Outcomes[i].Reward = slotRewardWithMultiplier(effective.Outcomes[i].Reward, multiplier)
			}
		}
		effective.FirstReward = slotRewardWithMultiplier(effective.FirstReward, multiplier)
	}
	if !c.HighBalanceEnabled || effective.HighBalanceBombProbability == nil || *effective.HighBalanceBombProbability == baseProbability {
		effective.HighBalanceBombProbability = nil
	}
	return SlotEffectiveTier{
		Tier: effective, BalanceRule: rule, RewardMultiplier: multiplier,
		RulesKey: slotRulesKey(effective, rule, multiplier), BalanceRules: c.slotBalanceRulesForTier(t),
	}
}

func (c SlotConfig) TierForBalance(t SlotTier, balance float64) SlotTier {
	return c.ResolveSlotTier(t, balance).Tier
}

func (c SlotConfig) SpinTierForBalance(t SlotTier, balance float64, req SlotSpinRequest) (SlotEffectiveTier, error) {
	effective := c.ResolveSlotTier(t, balance)
	if req.ExpectedRulesKey != "" && req.ExpectedRulesKey != effective.RulesKey {
		return SlotEffectiveTier{}, ErrSlotOddsChanged
	}
	if req.ExpectedRulesKey == "" {
		if effective.BalanceRule == SlotBalanceRuleLow || effective.BalanceRule == SlotBalanceRuleSuper {
			return SlotEffectiveTier{}, ErrSlotOddsChanged
		}
		if effective.BalanceRule == SlotBalanceRuleHigh && effective.Tier.BombRate != t.BombRate {
			return SlotEffectiveTier{}, ErrSlotOddsChanged
		}
	}
	if req.ExpectedBombProbability != nil && *req.ExpectedBombProbability != effective.Tier.BombProbability() {
		return SlotEffectiveTier{}, ErrSlotOddsChanged
	}
	return effective, nil
}

type SlotSpinRequest struct {
	Tier                    string `json:"tier" binding:"required"`
	RequestID               string `json:"request_id" binding:"required"`
	ExpectedBombProbability *int   `json:"expected_bomb_probability"`
	ExpectedRulesKey        string `json:"expected_rules_key"`
}

type SlotRound struct {
	ID           int64      `json:"id"`
	RequestID    string     `json:"request_id"`
	Date         string     `json:"date"`
	Tier         string     `json:"tier"`
	Outcome      string     `json:"outcome"`
	Cost         float64    `json:"cost"`
	Principal    float64    `json:"principal"`
	Reward       float64    `json:"reward"`
	StreakBonus  float64    `json:"streak_bonus"`
	Bomb         float64    `json:"bomb"`
	Streak       int        `json:"streak"`
	Status       string     `json:"status"`
	Awarded      float64    `json:"awarded"`
	BalanceAfter float64    `json:"balance_after"`
	CreatedAt    time.Time  `json:"created_at"`
	ExpiresAt    time.Time  `json:"expires_at"`
	SettledAt    *time.Time `json:"settled_at"`
}
type SlotTierStatus struct {
	SlotTier
	BaseBombProbability int               `json:"base_bomb_probability"`
	BaseBombRate        float64           `json:"base_bomb_rate"`
	Remaining           int               `json:"remaining"`
	Streak              int               `json:"streak"`
	BombUsed            float64           `json:"bomb_used"`
	MaxBomb             float64           `json:"max_bomb"`
	BalanceRule         string            `json:"balance_rule"`
	RewardMultiplier    float64           `json:"reward_multiplier"`
	RulesKey            string            `json:"rules_key"`
	BalanceRules        []SlotBalanceRule `json:"balance_rules"`
}
type SlotStatus struct {
	Enabled              bool             `json:"enabled"`
	HighBalanceThreshold float64          `json:"high_balance_threshold,omitempty"`
	Today                string           `json:"today"`
	Timezone             string           `json:"timezone"`
	ServerTime           time.Time        `json:"server_time"`
	Balance              float64          `json:"balance"`
	TodayNet             float64          `json:"today_net"`
	Tiers                []SlotTierStatus `json:"tiers"`
	Pending              *SlotRound       `json:"pending"`
	Records              []SlotRound      `json:"records"`
}
type SlotTierStats struct {
	Tier              string  `json:"tier"`
	Rounds            int     `json:"rounds"`
	Players           int     `json:"players"`
	Cost              float64 `json:"cost"`
	PrincipalReturned float64 `json:"principal_returned"`
	StakeKept         float64 `json:"stake_kept"`
	BombDeducted      float64 `json:"bomb_deducted"`
	Awarded           float64 `json:"awarded"`
	StreakAwarded     float64 `json:"streak_awarded"`
	PendingRewards    float64 `json:"pending_rewards"`
	PlatformNet       float64 `json:"platform_net"`
}
type SlotDailyStats struct {
	Date              string  `json:"date"`
	Rounds            int     `json:"rounds"`
	Players           int     `json:"players"`
	PaidCost          float64 `json:"paid_cost"`
	PrincipalReturned float64 `json:"principal_returned"`
	StakeKept         float64 `json:"stake_kept"`
	BombDeducted      float64 `json:"bomb_deducted"`
	FreeAwarded       float64 `json:"free_awarded"`
	PaidAwarded       float64 `json:"paid_awarded"`
	PendingRewards    float64 `json:"pending_rewards"`
	PlatformNet       float64 `json:"platform_net"`
}
type SlotUserStats struct {
	UserID        int64   `json:"user_id"`
	Username      string  `json:"username"`
	Email         string  `json:"email"`
	Rounds        int     `json:"rounds"`
	PaidCost      float64 `json:"paid_cost"`
	StakeKept     float64 `json:"stake_kept"`
	BombDeducted  float64 `json:"bomb_deducted"`
	Awarded       float64 `json:"awarded"`
	StreakAwarded float64 `json:"streak_awarded"`
	UserNet       float64 `json:"user_net"`
}
type SlotStats struct {
	Today             string           `json:"today"`
	Range             string           `json:"range"`
	StartDate         string           `json:"start_date"`
	EndDate           string           `json:"end_date"`
	Rounds            int              `json:"rounds"`
	Players           int              `json:"players"`
	FreeAwarded       float64          `json:"free_awarded"`
	PaidCost          float64          `json:"paid_cost"`
	PrincipalReturned float64          `json:"principal_returned"`
	StakeKept         float64          `json:"stake_kept"`
	PaidAwarded       float64          `json:"paid_awarded"`
	BombDeducted      float64          `json:"bomb_deducted"`
	StreakAwarded     float64          `json:"streak_awarded"`
	PendingRewards    float64          `json:"pending_rewards"`
	PlatformNet       float64          `json:"platform_net"`
	FreeNet           float64          `json:"free_net"`
	PaidNet           float64          `json:"paid_net"`
	DoubleWins        int              `json:"double_wins"`
	DoubleLosses      int              `json:"double_losses"`
	DoublePlatformNet float64          `json:"double_platform_net"`
	ByTier            []SlotTierStats  `json:"by_tier"`
	Daily             []SlotDailyStats `json:"daily"`
	TopWinners        []SlotUserStats  `json:"top_winners"`
	TopContributors   []SlotUserStats  `json:"top_contributors"`
}
type SlotRepository interface {
	Config(context.Context) (SlotConfig, error)
	SaveConfig(context.Context, SlotConfig) error
	Status(context.Context, int64, time.Time) (*SlotStatus, error)
	Spin(context.Context, int64, SlotSpinRequest, time.Time, func(int) (int, error)) (*SlotRound, error)
	Settle(context.Context, int64, int64, string, time.Time, func(int) (int, error)) (*SlotRound, error)
	ExpiredUsers(context.Context, time.Time) ([]int64, error)
	Stats(context.Context, string, string) (*SlotStats, error)
}

// SlotResult is pure: the repository persists its result and the balance change atomically.
func SlotResult(t SlotTier, roll, plays, streak int, balance float64) SlotRound {
	o := t.Outcomes[len(t.Outcomes)-1]
	for _, v := range t.Outcomes {
		if roll < v.Probability {
			o = v
			break
		}
		roll -= v.Probability
	}
	if t.ID == "free" && plays == 0 && (o.Kind == "miss" || o.Kind == "bomb") {
		o = SlotOutcome{"guaranteed", "win", 0, t.FirstReward}
	}
	r := SlotRound{Tier: t.ID, Outcome: o.ID, Cost: t.Cost, Reward: o.Reward, Status: "settled", Streak: streak}
	switch o.Kind {
	case "win":
		r.Principal = t.Cost
		r.Streak++
		for i, n := range []int{3, 5, 7} {
			if r.Streak == n {
				r.StreakBonus = t.StreakBonuses[i]
			}
		}
		if r.Streak >= 7 {
			r.Streak = 0
		}
		r.Status = "pending"
	case "refund":
		r.Principal = t.Cost
	case "bomb":
		r.Bomb = SlotMaxBomb(t, balance)
		r.Streak = 0
	default:
		r.Streak = 0
	}
	return r
}
func SlotMaxBomb(t SlotTier, balance float64) float64 {
	available := math.Max(0, balance-t.Cost)
	return math.Floor(math.Min(available*t.BombRate, available)*1e8) / 1e8
}
func slotRandom(n int) (int, error) {
	v, e := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if e != nil {
		return 0, e
	}
	return int(v.Int64()), nil
}

type SlotService struct {
	repo         SlotRepository
	authCache    APIKeyAuthCacheInvalidator
	billingCache *BillingCacheService
	now          func() time.Time
	cancel       context.CancelFunc
	done         chan struct{}
}

// The worker settles abandoned rewards after 60 seconds; application cleanup calls Stop.
func NewSlotService(repo SlotRepository, auth APIKeyAuthCacheInvalidator, billing *BillingCacheService) *SlotService {
	s := &SlotService{repo: repo, authCache: auth, billingCache: billing, now: time.Now}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	s.cancel = cancel
	s.done = done
	go func() {
		defer close(done)
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				work, c := context.WithTimeout(ctx, 20*time.Second)
				uids, err := repo.ExpiredUsers(work, s.now())
				if err != nil {
					slog.Error("slot reward expiry scan failed", "error", err)
				}
				for _, uid := range uids {
					if _, err = s.Status(work, uid); err != nil && work.Err() == nil {
						slog.Error("slot reward expiry failed", "user_id", uid, "error", err)
					}
				}
				c()
			}
		}
	}()
	return s
}
func (s *SlotService) Stop() {
	if s.cancel != nil {
		s.cancel()
		<-s.done
	}
}
func (s *SlotService) invalidate(ctx context.Context, uid int64) {
	c, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if s.authCache != nil {
		s.authCache.InvalidateAuthCacheByUserID(c, uid)
	}
	if s.billingCache != nil {
		_ = s.billingCache.InvalidateUserBalance(c, uid)
	}
}
func (s *SlotService) Config(ctx context.Context) (SlotConfig, error) { return s.repo.Config(ctx) }
func (s *SlotService) SaveConfig(ctx context.Context, c SlotConfig) error {
	if err := c.Validate(); err != nil {
		return err
	}
	return s.repo.SaveConfig(ctx, c)
}
func (s *SlotService) Status(ctx context.Context, uid int64) (*SlotStatus, error) {
	v, e := s.repo.Status(ctx, uid, s.now())
	if e == nil {
		s.invalidate(ctx, uid)
	}
	return v, e
}
func (s *SlotService) Spin(ctx context.Context, uid int64, req SlotSpinRequest) (*SlotRound, error) {
	v, e := s.repo.Spin(ctx, uid, req, s.now(), slotRandom)
	if e == nil {
		s.invalidate(ctx, uid)
	}
	return v, e
}
func (s *SlotService) Settle(ctx context.Context, uid, id int64, action string) (*SlotRound, error) {
	if action != "collect" && action != "double" {
		return nil, ErrSlotRequest
	}
	v, e := s.repo.Settle(ctx, uid, id, action, s.now(), slotRandom)
	if e == nil {
		s.invalidate(ctx, uid)
	}
	return v, e
}
func NormalizeSlotStatsRange(rng string) (string, error) {
	switch rng {
	case "", "today":
		return "today", nil
	case "7d", "30d", "all":
		return rng, nil
	default:
		return "", ErrSlotRequest
	}
}

func (s *SlotService) Stats(ctx context.Context, rng string) (*SlotStats, error) {
	normalized, err := NormalizeSlotStatsRange(rng)
	if err != nil {
		return nil, err
	}
	return s.repo.Stats(ctx, checkinDate(s.now()), normalized)
}
