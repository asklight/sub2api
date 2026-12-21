package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
)

var (
	ErrReliefRequest         = infraerrors.BadRequest("RELIEF_INVALID_REQUEST", "Invalid relief request")
	ErrReliefConfig          = infraerrors.BadRequest("RELIEF_INVALID_CONFIG", "Invalid relief configuration")
	ErrReliefTermsChanged    = infraerrors.Conflict("RELIEF_TERMS_CHANGED", "The relief terms changed. Review and accept them again.")
	ErrReliefDisabled        = infraerrors.Forbidden("RELIEF_DISABLED", "Emergency relief is currently disabled")
	ErrReliefActive          = infraerrors.Conflict("RELIEF_ACTIVE", "You already have an open relief loan")
	ErrReliefBalance         = infraerrors.Forbidden("RELIEF_BALANCE", "Your balance does not meet the relief threshold")
	ErrReliefAge             = infraerrors.Forbidden("RELIEF_AGE", "Your account does not meet the minimum age")
	ErrReliefCooldown        = infraerrors.Conflict("RELIEF_COOLDOWN", "The relief cooldown has not ended")
	ErrReliefDailyCap        = infraerrors.Conflict("RELIEF_DAILY_CAP", "Today's site-wide relief cap has been reached")
	ErrReliefNotFound        = infraerrors.NotFound("RELIEF_NOT_FOUND", "Relief loan not found")
	ErrReliefAmount          = infraerrors.BadRequest("RELIEF_AMOUNT", "Invalid repayment amount")
	ErrReliefRequestConflict = infraerrors.Conflict("RELIEF_REQUEST_CONFLICT", "The request conflicts with an earlier relief request")

	ErrReliefInvalidRequest = ErrReliefRequest
	ErrReliefInvalidConfig  = ErrReliefConfig
	ErrReliefTerms          = ErrReliefTermsChanged
	ErrReliefConflict       = ErrReliefRequestConflict
)

const (
	ReliefRulesVersion = "relief-v1"
	reliefPageLimit    = 100
)

var reliefLocation = time.FixedZone("Asia/Shanghai", 8*60*60)

type ReliefConfig struct {
	Enabled        bool  `json:"enabled"`
	ThresholdCents int64 `json:"threshold_cents"`
	PrincipalCents int64 `json:"principal_cents"`
	InterestBps    int64 `json:"interest_bps"`
	TermDays       int64 `json:"term_days"`
	CooldownDays   int64 `json:"cooldown_days"`
	MinAccountDays int64 `json:"min_account_days"`
	DailyCapCents  int64 `json:"daily_cap_cents"`
	ReserveCents   int64 `json:"reserve_cents"`
}

func DefaultReliefConfig() ReliefConfig {
	return ReliefConfig{
		Enabled:        false,
		ThresholdCents: 500,
		PrincipalCents: 1000,
		InterestBps:    500,
		TermDays:       7,
		CooldownDays:   7,
		MinAccountDays: 7,
		DailyCapCents:  10000,
		ReserveCents:   100,
	}
}

func (c ReliefConfig) Validate() error {
	if c.ThresholdCents < 1 || c.ThresholdCents > 100000 ||
		c.PrincipalCents < 1 || c.PrincipalCents > 100000 ||
		c.InterestBps < 0 || c.InterestBps > 1000 ||
		c.TermDays < 1 || c.TermDays > 90 ||
		c.CooldownDays < 0 || c.CooldownDays > 365 ||
		c.MinAccountDays < 0 || c.MinAccountDays > 365 ||
		c.DailyCapCents < c.PrincipalCents || c.DailyCapCents > 10000000 ||
		c.ReserveCents < 0 || c.ReserveCents > 100000 {
		return ErrReliefConfig
	}
	return nil
}

func (c *ReliefConfig) UnmarshalJSON(data []byte) error {
	type reliefConfigJSON ReliefConfig
	decoded := reliefConfigJSON(DefaultReliefConfig())
	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}
	*c = ReliefConfig(decoded)
	return nil
}

func ReliefInterestCents(principalCents, interestBps int64) int64 {
	return (principalCents*interestBps + 5000) / 10000
}

func (c ReliefConfig) Quote() (interestCents, totalCents int64) {
	interestCents = ReliefInterestCents(c.PrincipalCents, c.InterestBps)
	return interestCents, c.PrincipalCents + interestCents
}

func ReliefTermsKey(c ReliefConfig) string {
	interestCents, totalCents := c.Quote()
	payload := struct {
		RulesVersion   string `json:"rules_version"`
		Enabled        bool   `json:"enabled"`
		ThresholdCents int64  `json:"threshold_cents"`
		PrincipalCents int64  `json:"principal_cents"`
		InterestBps    int64  `json:"interest_bps"`
		TermDays       int64  `json:"term_days"`
		CooldownDays   int64  `json:"cooldown_days"`
		MinAccountDays int64  `json:"min_account_days"`
		DailyCapCents  int64  `json:"daily_cap_cents"`
		ReserveCents   int64  `json:"reserve_cents"`
		InterestCents  int64  `json:"interest_cents"`
		TotalCents     int64  `json:"total_cents"`
	}{
		RulesVersion:   ReliefRulesVersion,
		Enabled:        c.Enabled,
		ThresholdCents: c.ThresholdCents,
		PrincipalCents: c.PrincipalCents,
		InterestBps:    c.InterestBps,
		TermDays:       c.TermDays,
		CooldownDays:   c.CooldownDays,
		MinAccountDays: c.MinAccountDays,
		DailyCapCents:  c.DailyCapCents,
		ReserveCents:   c.ReserveCents,
		InterestCents:  interestCents,
		TotalCents:     totalCents,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func ReliefDay(now time.Time) string {
	return now.In(reliefLocation).Format("2006-01-02")
}

func ReliefDayStart(now time.Time) time.Time {
	local := now.In(reliefLocation)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, reliefLocation)
}

func ReliefDayEnd(now time.Time) time.Time {
	return ReliefDayStart(now).Add(24 * time.Hour)
}

func ReliefRequestHash(parts ...string) []byte {
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return sum[:]
}

func validReliefRequestID(raw string) (string, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil {
		return "", ErrReliefRequest
	}
	return id.String(), nil
}

type ReliefLoan struct {
	ID             int64      `json:"id"`
	UserID         int64      `json:"user_id"`
	PrincipalCents int64      `json:"principal_cents"`
	InterestBps    int64      `json:"interest_bps"`
	InterestCents  int64      `json:"interest_cents"`
	PaidCents      int64      `json:"paid_cents"`
	RemainingCents int64      `json:"remaining_cents"`
	ReserveCents   int64      `json:"reserve_cents"`
	CreatedAt      time.Time  `json:"created_at"`
	DueAt          time.Time  `json:"due_at"`
	ClosedAt       *time.Time `json:"closed_at"`
	Overdue        bool       `json:"overdue"`
}

type ReliefTransaction struct {
	ID           int64     `json:"id"`
	LoanID       int64     `json:"loan_id"`
	Kind         string    `json:"kind"`
	AmountCents  int64     `json:"amount_cents"`
	BalanceAfter float64   `json:"balance_after"`
	CreatedAt    time.Time `json:"created_at"`
}

type ReliefStatus struct {
	Balance        float64             `json:"balance"`
	Config         ReliefConfig        `json:"config"`
	Eligible       bool                `json:"eligible"`
	Reason         string              `json:"reason"`
	NextEligibleAt *time.Time          `json:"next_eligible_at"`
	InterestCents  int64               `json:"interest_cents"`
	TotalCents     int64               `json:"total_cents"`
	TermsKey       string              `json:"terms_key"`
	Active         *ReliefLoan         `json:"active"`
	Loans          []ReliefLoan        `json:"loans"`
	Transactions   []ReliefTransaction `json:"transactions"`
}

type ReliefBorrowRequest struct {
	RequestID string `json:"request_id"`
	TermsKey  string `json:"terms_key"`
	Accepted  bool   `json:"accepted"`
}

type ReliefRepayRequest struct {
	RequestID   string `json:"request_id"`
	LoanID      int64  `json:"loan_id"`
	AmountCents int64  `json:"amount_cents"`
}

type ReliefAdminStats struct {
	ActiveCount           int64 `json:"active_count"`
	OverdueCount          int64 `json:"overdue_count"`
	IssuedCents           int64 `json:"issued_cents"`
	TodayIssuedCents      int64 `json:"today_issued_cents"`
	RepaidCents           int64 `json:"repaid_cents"`
	InterestReceivedCents int64 `json:"interest_received_cents"`
	OutstandingCents      int64 `json:"outstanding_cents"`
}

type ReliefAdminLoan struct {
	ReliefLoan
	Username string `json:"username"`
	Email    string `json:"email"`
}

type ReliefAdmin struct {
	Config ReliefConfig      `json:"config"`
	Stats  ReliefAdminStats  `json:"stats"`
	Items  []ReliefAdminLoan `json:"items"`
	Total  int64             `json:"total"`
}

type ReliefRepository interface {
	Status(context.Context, int64, time.Time) (*ReliefStatus, error)
	Borrow(context.Context, int64, ReliefBorrowRequest, time.Time) (*ReliefTransaction, error)
	Repay(context.Context, int64, ReliefRepayRequest, time.Time) (*ReliefTransaction, error)
	Admin(context.Context, int, int, string, time.Time) (*ReliefAdmin, error)
	SaveConfig(context.Context, ReliefConfig) error
	AutoRepay(context.Context, time.Time) ([]int64, error)
}

type ReliefService struct {
	repo         ReliefRepository
	authCache    APIKeyAuthCacheInvalidator
	billingCache *BillingCacheService
	now          func() time.Time
	stopOnce     sync.Once
	cancel       context.CancelFunc
	done         chan struct{}
	autoInterval time.Duration
}

func NewReliefService(repo ReliefRepository, auth APIKeyAuthCacheInvalidator, billing *BillingCacheService) *ReliefService {
	svc := &ReliefService{repo: repo, authCache: auth, billingCache: billing, now: time.Now}
	ctx, cancel := context.WithCancel(context.Background())
	svc.cancel = cancel
	svc.done = make(chan struct{})
	svc.startAutoRepay(ctx, 5*time.Minute)
	return svc
}

func (s *ReliefService) startAutoRepay(ctx context.Context, interval time.Duration) {
	s.autoInterval = interval
	go s.runAutoRepay(ctx)
}

func (s *ReliefService) runAutoRepay(ctx context.Context) {
	defer close(s.done)
	interval := s.autoInterval
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.runAutoRepayOnce(ctx)
		}
	}
}

func (s *ReliefService) runAutoRepayOnce(ctx context.Context) {
	work, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	uids, err := s.repo.AutoRepay(work, s.now())
	if err != nil && work.Err() == nil {
		slog.Error("relief auto repayment failed", "error", err)
	}
	// A canceled sweep may have already committed some repayments. Allow one
	// bounded cache flush for the whole batch, even during shutdown.
	flush, finish := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer finish()
	for _, uid := range uids {
		s.invalidateCaches(flush, uid)
	}
}

func (s *ReliefService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() {
		if s.cancel != nil {
			s.cancel()
		}
		if s.done != nil {
			<-s.done
		}
	})
}

func (s *ReliefService) invalidate(ctx context.Context, uid int64) {
	cacheCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	s.invalidateCaches(cacheCtx, uid)
}

func (s *ReliefService) invalidateCaches(cacheCtx context.Context, uid int64) {
	if s.authCache != nil {
		s.authCache.InvalidateAuthCacheByUserID(cacheCtx, uid)
	}
	if s.billingCache != nil {
		_ = s.billingCache.InvalidateUserBalance(cacheCtx, uid)
	}
}

func (s *ReliefService) Status(ctx context.Context, uid int64) (*ReliefStatus, error) {
	return s.repo.Status(ctx, uid, s.now())
}

func (s *ReliefService) Borrow(ctx context.Context, uid int64, req ReliefBorrowRequest) (*ReliefTransaction, error) {
	normalized, err := validReliefRequestID(req.RequestID)
	if err != nil || strings.TrimSpace(req.TermsKey) == "" || !req.Accepted {
		return nil, ErrReliefRequest
	}
	req.RequestID = normalized
	tx, err := s.repo.Borrow(ctx, uid, req, s.now())
	if err != nil {
		return nil, err
	}
	s.invalidate(ctx, uid)
	return tx, nil
}

func (s *ReliefService) Repay(ctx context.Context, uid int64, req ReliefRepayRequest) (*ReliefTransaction, error) {
	normalized, err := validReliefRequestID(req.RequestID)
	if err != nil || req.LoanID <= 0 || req.AmountCents <= 0 {
		return nil, ErrReliefRequest
	}
	req.RequestID = normalized
	tx, err := s.repo.Repay(ctx, uid, req, s.now())
	if err != nil {
		return nil, err
	}
	s.invalidate(ctx, uid)
	return tx, nil
}

func (s *ReliefService) Admin(ctx context.Context, page, pageSize int, filter string) (*ReliefAdmin, error) {
	if page < 1 || pageSize < 1 || pageSize > reliefPageLimit {
		return nil, ErrReliefRequest
	}
	if filter == "" {
		filter = "all"
	}
	switch filter {
	case "all", "active", "overdue", "closed":
	default:
		return nil, ErrReliefRequest
	}
	return s.repo.Admin(ctx, page, pageSize, filter, s.now())
}

func (s *ReliefService) SaveConfig(ctx context.Context, c ReliefConfig) error {
	if err := c.Validate(); err != nil {
		return err
	}
	return s.repo.SaveConfig(ctx, c)
}

func ReliefPageOffset(page, pageSize int) (int64, error) {
	if page < 1 || pageSize < 1 || pageSize > reliefPageLimit {
		return 0, ErrReliefRequest
	}
	maxInt := int64(^uint(0) >> 1)
	if int64(page) > maxInt/int64(pageSize) {
		return 0, ErrReliefRequest
	}
	return int64(page-1) * int64(pageSize), nil
}
