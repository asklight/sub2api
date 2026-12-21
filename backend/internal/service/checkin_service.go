package service

import (
	"context"
	"crypto/rand"
	"math"
	"math/big"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrCheckinDuplicate = infraerrors.Conflict("CHECKIN_ALREADY_CLAIMED", "You have already checked in today")
	ErrCheckinDisabled  = infraerrors.Forbidden("CHECKIN_DISABLED", "This check-in mode is disabled")
	ErrCheckinBet       = infraerrors.BadRequest("CHECKIN_INVALID_BET", "Stake must be at least $0.01 and must not exceed your available balance")
	ErrCheckinConfig    = infraerrors.BadRequest("CHECKIN_INVALID_CONFIG", "Invalid reward or multiplier range")
)

type CheckinConfig struct {
	Enabled       bool    `json:"enabled"`
	LuckEnabled   bool    `json:"luck_enabled"`
	MinReward     float64 `json:"min_reward"`
	MaxReward     float64 `json:"max_reward"`
	MinMultiplier float64 `json:"min_multiplier"`
	MaxMultiplier float64 `json:"max_multiplier"`
}

func (c CheckinConfig) Validate() error {
	for _, v := range []float64{c.MinReward, c.MaxReward, c.MinMultiplier, c.MaxMultiplier} {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v*100-math.Round(v*100)) > 0.000001 {
			return ErrCheckinConfig
		}
	}
	if c.MinReward < 0 || c.MaxReward < c.MinReward || c.MaxReward > 100 || c.MinMultiplier < 0 || c.MaxMultiplier < c.MinMultiplier || c.MaxMultiplier > 10 {
		return ErrCheckinConfig
	}
	return nil
}

type CheckinRecord struct {
	Date         string    `json:"date"`
	CheckinType  string    `json:"checkin_type"`
	RewardAmount float64   `json:"reward_amount"`
	BetAmount    float64   `json:"bet_amount"`
	Multiplier   float64   `json:"multiplier"`
	BalanceAfter float64   `json:"balance_after"`
	StreakDays   int       `json:"streak_days"`
	CreatedAt    time.Time `json:"created_at"`
}

type CheckinStatus struct {
	CheckinConfig
	Today       string         `json:"today"`
	Timezone    string         `json:"timezone"`
	CanCheckin  bool           `json:"can_checkin"`
	StreakDays  int            `json:"streak_days"`
	Balance     float64        `json:"balance"`
	Concurrency int            `json:"concurrency"`
	TodayRecord *CheckinRecord `json:"today_record"`
}

type CheckinRequest struct {
	BetAmount     float64 `json:"bet_amount"`
	UseMaxBalance bool    `json:"use_max_balance"`
}

type CheckinRepository interface {
	Config(context.Context) (CheckinConfig, error)
	SaveConfig(context.Context, CheckinConfig) error
	Status(context.Context, int64, string) (*CheckinStatus, error)
	Calendar(context.Context, int64, string, string) ([]CheckinRecord, error)
	AdminOverview(context.Context, CheckinAdminQuery) (*CheckinOverview, error)
	AdminHistory(context.Context, int64, CheckinAdminQuery) (*CheckinHistory, error)
	Claim(context.Context, int64, string, string, CheckinRequest, func(float64, float64) (float64, error)) (*CheckinRecord, error)
}

type CheckinService struct {
	repo         CheckinRepository
	authCache    APIKeyAuthCacheInvalidator
	billingCache *BillingCacheService
	now          func() time.Time
}

func NewCheckinService(repo CheckinRepository, authCache APIKeyAuthCacheInvalidator, billingCache *BillingCacheService) *CheckinService {
	return &CheckinService{repo: repo, authCache: authCache, billingCache: billingCache, now: time.Now}
}

// A single timezone prevents claiming again by changing a browser timezone.
func checkinDate(now time.Time) string {
	return now.In(time.FixedZone("Asia/Shanghai", 8*60*60)).Format("2006-01-02")
}

func CheckinDraw(min, max float64) (float64, error) {
	lo, hi := int64(math.Round(min*100)), int64(math.Round(max*100))
	n, err := rand.Int(rand.Reader, big.NewInt(hi-lo+1))
	if err != nil {
		return 0, err
	}
	return float64(lo+n.Int64()) / 100, nil
}

func (s *CheckinService) Config(ctx context.Context) (CheckinConfig, error) {
	return s.repo.Config(ctx)
}
func (s *CheckinService) SaveConfig(ctx context.Context, c CheckinConfig) error {
	if err := c.Validate(); err != nil {
		return err
	}
	return s.repo.SaveConfig(ctx, c)
}
func (s *CheckinService) Status(ctx context.Context, uid int64) (*CheckinStatus, error) {
	return s.repo.Status(ctx, uid, checkinDate(s.now()))
}
func (s *CheckinService) Calendar(ctx context.Context, uid int64) ([]CheckinRecord, error) {
	today := checkinDate(s.now())
	d, _ := time.Parse("2006-01-02", today)
	return s.repo.Calendar(ctx, uid, d.AddDate(0, 0, -41).Format("2006-01-02"), today)
}
func (s *CheckinService) Claim(ctx context.Context, uid int64, mode string, req CheckinRequest) (*CheckinRecord, error) {
	if math.IsNaN(req.BetAmount) || math.IsInf(req.BetAmount, 0) {
		return nil, ErrCheckinBet
	}
	record, err := s.repo.Claim(ctx, uid, checkinDate(s.now()), mode, req, CheckinDraw)
	if err != nil {
		return nil, err
	}
	// Invalidate only after the transaction commits, including losses from luck claims.
	cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if s.authCache != nil {
		s.authCache.InvalidateAuthCacheByUserID(cacheCtx, uid)
	}
	if s.billingCache != nil {
		_ = s.billingCache.InvalidateUserBalance(cacheCtx, uid)
	}
	return record, nil
}
