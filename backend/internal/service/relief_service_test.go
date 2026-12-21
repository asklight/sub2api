package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type reliefRepoStub struct {
	borrowReq    ReliefBorrowRequest
	repayReq     ReliefRepayRequest
	adminPage    int
	adminSize    int
	adminKind    string
	config       ReliefConfig
	autoCalls    int
	autoUsers    []int64
	autoErr      error
	autoDeadline time.Time
}

func (r *reliefRepoStub) Status(context.Context, int64, time.Time) (*ReliefStatus, error) {
	return &ReliefStatus{Loans: []ReliefLoan{}, Transactions: []ReliefTransaction{}}, nil
}
func (r *reliefRepoStub) Borrow(_ context.Context, uid int64, req ReliefBorrowRequest, now time.Time) (*ReliefTransaction, error) {
	r.borrowReq = req
	return &ReliefTransaction{ID: 1, LoanID: 2, Kind: "borrow", AmountCents: 1000, CreatedAt: now}, nil
}
func (r *reliefRepoStub) Repay(_ context.Context, uid int64, req ReliefRepayRequest, now time.Time) (*ReliefTransaction, error) {
	r.repayReq = req
	return &ReliefTransaction{ID: 3, LoanID: req.LoanID, Kind: "repay", AmountCents: req.AmountCents, CreatedAt: now}, nil
}
func (r *reliefRepoStub) Admin(_ context.Context, page, pageSize int, filter string, _ time.Time) (*ReliefAdmin, error) {
	r.adminPage, r.adminSize, r.adminKind = page, pageSize, filter
	return &ReliefAdmin{Items: []ReliefAdminLoan{}}, nil
}
func (r *reliefRepoStub) SaveConfig(_ context.Context, c ReliefConfig) error {
	r.config = c
	return nil
}
func (r *reliefRepoStub) AutoRepay(ctx context.Context, _ time.Time) ([]int64, error) {
	r.autoCalls++
	r.autoDeadline, _ = ctx.Deadline()
	return r.autoUsers, r.autoErr
}

type reliefInvalidatorStub struct {
	users     []int64
	deadlines []time.Time
}

func (r *reliefInvalidatorStub) InvalidateAuthCacheByKey(context.Context, string) {}
func (r *reliefInvalidatorStub) InvalidateAuthCacheByUserID(ctx context.Context, uid int64) {
	r.users = append(r.users, uid)
	deadline, _ := ctx.Deadline()
	r.deadlines = append(r.deadlines, deadline)
}
func (r *reliefInvalidatorStub) InvalidateAuthCacheByGroupID(context.Context, int64) {}

type reliefBalanceCacheStub struct {
	invalidated []int64
}

func (c *reliefBalanceCacheStub) GetUserBalance(context.Context, int64) (float64, error) {
	return 0, errors.New("unused")
}
func (c *reliefBalanceCacheStub) SetUserBalance(context.Context, int64, float64) error { return nil }
func (c *reliefBalanceCacheStub) DeductUserBalance(context.Context, int64, float64) error {
	return nil
}
func (c *reliefBalanceCacheStub) InvalidateUserBalance(_ context.Context, uid int64) error {
	c.invalidated = append(c.invalidated, uid)
	return nil
}
func (c *reliefBalanceCacheStub) GetSubscriptionCache(context.Context, int64, int64) (*SubscriptionCacheData, error) {
	return nil, nil
}
func (c *reliefBalanceCacheStub) SetSubscriptionCache(context.Context, int64, int64, *SubscriptionCacheData) error {
	return nil
}
func (c *reliefBalanceCacheStub) UpdateSubscriptionUsage(context.Context, int64, int64, float64) error {
	return nil
}
func (c *reliefBalanceCacheStub) InvalidateSubscriptionCache(context.Context, int64, int64) error {
	return nil
}
func (c *reliefBalanceCacheStub) GetAPIKeyRateLimit(context.Context, int64) (*APIKeyRateLimitCacheData, error) {
	return nil, nil
}
func (c *reliefBalanceCacheStub) SetAPIKeyRateLimit(context.Context, int64, *APIKeyRateLimitCacheData) error {
	return nil
}
func (c *reliefBalanceCacheStub) UpdateAPIKeyRateLimitUsage(context.Context, int64, float64) error {
	return nil
}
func (c *reliefBalanceCacheStub) InvalidateAPIKeyRateLimit(context.Context, int64) error {
	return nil
}
func (c *reliefBalanceCacheStub) GetUserPlatformQuotaCache(context.Context, int64, string) (*UserPlatformQuotaCacheEntry, bool, error) {
	return nil, false, nil
}
func (c *reliefBalanceCacheStub) SetUserPlatformQuotaCache(context.Context, int64, string, *UserPlatformQuotaCacheEntry, time.Duration) error {
	return nil
}
func (c *reliefBalanceCacheStub) DeleteUserPlatformQuotaCache(context.Context, int64, string) error {
	return nil
}
func (c *reliefBalanceCacheStub) IncrUserPlatformQuotaUsageCache(context.Context, int64, string, float64, time.Duration, bool) error {
	return nil
}
func (c *reliefBalanceCacheStub) PopDirtyUserPlatformQuotaKeys(context.Context, int) ([]UserPlatformQuotaKey, error) {
	return nil, nil
}
func (c *reliefBalanceCacheStub) ReaddDirtyUserPlatformQuotaKeys(context.Context, []UserPlatformQuotaKey) error {
	return nil
}
func (c *reliefBalanceCacheStub) BatchGetUserPlatformQuotaCache(context.Context, []UserPlatformQuotaKey) ([]*UserPlatformQuotaCacheEntry, error) {
	return nil, nil
}

func TestReliefConfigDefaultsValidationAndJSONIntegers(t *testing.T) {
	c := DefaultReliefConfig()
	if c.Enabled || c.ThresholdCents != 500 || c.PrincipalCents != 1000 || c.InterestBps != 500 ||
		c.TermDays != 7 || c.CooldownDays != 7 || c.MinAccountDays != 7 || c.DailyCapCents != 10000 || c.ReserveCents != 100 {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err = json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	for name := range fields {
		if name == "enabled" {
			continue
		}
		if _, ok := fields[name].(float64); !ok {
			t.Fatalf("%s is not a JSON number", name)
		}
	}

	invalid := []func(*ReliefConfig){
		func(v *ReliefConfig) { v.ThresholdCents = 0 },
		func(v *ReliefConfig) { v.PrincipalCents = 100001 },
		func(v *ReliefConfig) { v.InterestBps = -1 },
		func(v *ReliefConfig) { v.InterestBps = 1001 },
		func(v *ReliefConfig) { v.TermDays = 0 },
		func(v *ReliefConfig) { v.TermDays = 91 },
		func(v *ReliefConfig) { v.CooldownDays = -1 },
		func(v *ReliefConfig) { v.MinAccountDays = 366 },
		func(v *ReliefConfig) { v.DailyCapCents = v.PrincipalCents - 1 },
		func(v *ReliefConfig) { v.DailyCapCents = 10000001 },
		func(v *ReliefConfig) { v.ReserveCents = 100001 },
	}
	for i, mutate := range invalid {
		bad := c
		mutate(&bad)
		if bad.Validate() != ErrReliefConfig {
			t.Fatalf("case %d accepted %+v", i, bad)
		}
	}
}

func TestReliefInterestRoundingQuoteAndTermsKey(t *testing.T) {
	for _, tc := range []struct {
		principal, bps, want int64
	}{
		{1000, 500, 50},
		{1, 1, 0},
		{20, 250, 1},
		{10001, 500, 500},
		{9999, 500, 500},
		{1, 4999, 0},
		{1, 5000, 1},
	} {
		if got := ReliefInterestCents(tc.principal, tc.bps); got != tc.want {
			t.Fatalf("%d*%d bps: got %d want %d", tc.principal, tc.bps, got, tc.want)
		}
	}
	c := DefaultReliefConfig()
	c.Enabled = true
	interest, total := c.Quote()
	key := ReliefTermsKey(c)
	if interest != 50 || total != 1050 || key == "" {
		t.Fatalf("quote=(%d,%d), key=%q", interest, total, key)
	}
	changed := c
	changed.ReserveCents++
	if ReliefTermsKey(changed) == key {
		t.Fatal("terms key did not change with reserve snapshot")
	}
	if ReliefTermsKey(c) != key {
		t.Fatal("terms key is unstable")
	}
}

func TestReliefShanghaiDayAndPageOffset(t *testing.T) {
	before := time.Date(2026, 12, 20, 15, 59, 59, 0, time.UTC)
	if got := ReliefDay(before); got != "2026-12-20" {
		t.Fatal(got)
	}
	if got := ReliefDay(before.Add(time.Second)); got != "2026-12-21" {
		t.Fatal(got)
	}
	if got := ReliefDayStart(before.Add(time.Second)); !got.Equal(time.Date(2026, 12, 20, 16, 0, 0, 0, time.UTC)) {
		t.Fatal(got)
	}
	if got := ReliefDayEnd(before.Add(time.Second)); !got.Equal(time.Date(2026, 12, 21, 16, 0, 0, 0, time.UTC)) {
		t.Fatal(got)
	}
	if _, err := ReliefPageOffset(0, 20); err != ErrReliefRequest {
		t.Fatal(err)
	}
	if _, err := ReliefPageOffset(1, 101); err != ErrReliefRequest {
		t.Fatal(err)
	}
	if got, err := ReliefPageOffset(3, 20); err != nil || got != 40 {
		t.Fatalf("offset=%d err=%v", got, err)
	}
}

func TestReliefServiceValidatesAndInvalidatesAfterCommit(t *testing.T) {
	repo := &reliefRepoStub{}
	auth := &reliefInvalidatorStub{}
	balanceCache := &reliefBalanceCacheStub{}
	billing := NewBillingCacheService(balanceCache, nil, nil, nil, nil, nil, &config.Config{}, nil)
	t.Cleanup(billing.Stop)
	svc := NewReliefService(repo, auth, billing)
	svc.now = func() time.Time { return time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC) }
	t.Cleanup(svc.Stop)

	if _, err := svc.Borrow(context.Background(), 7, ReliefBorrowRequest{
		RequestID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", TermsKey: "terms", Accepted: false,
	}); err != ErrReliefRequest {
		t.Fatalf("unaccepted borrow: %v", err)
	}
	if _, err := svc.Repay(context.Background(), 7, ReliefRepayRequest{
		RequestID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", LoanID: 1, AmountCents: 0,
	}); err != ErrReliefRequest {
		t.Fatalf("zero repay: %v", err)
	}
	if _, err := svc.Admin(context.Background(), 1, 20, "pending"); err != ErrReliefRequest {
		t.Fatalf("invalid filter: %v", err)
	}
	bad := DefaultReliefConfig()
	bad.PrincipalCents = 0
	if err := svc.SaveConfig(context.Background(), bad); err != ErrReliefConfig {
		t.Fatalf("invalid config: %v", err)
	}
	if len(auth.users) != 0 || len(balanceCache.invalidated) != 0 {
		t.Fatal("invalid request invalidated cache")
	}

	borrow, err := svc.Borrow(context.Background(), 7, ReliefBorrowRequest{
		RequestID: "f47ac10b-58cc-4372-a567-0e02b2c3d479", TermsKey: "terms", Accepted: true,
	})
	if err != nil || borrow.Kind != "borrow" || repo.borrowReq.RequestID == "" {
		t.Fatalf("borrow: %+v %v", borrow, err)
	}
	repay, err := svc.Repay(context.Background(), 7, ReliefRepayRequest{
		RequestID: "f47ac10b-58cc-4372-a567-0e02b2c3d480", LoanID: 2, AmountCents: 25,
	})
	if err != nil || repay.Kind != "repay" || repo.repayReq.AmountCents != 25 {
		t.Fatalf("repay: %+v %v", repay, err)
	}
	if len(auth.users) != 2 || auth.users[0] != 7 || auth.users[1] != 7 ||
		len(balanceCache.invalidated) != 2 || balanceCache.invalidated[0] != 7 || balanceCache.invalidated[1] != 7 {
		t.Fatalf("cache invalidations auth=%v billing=%v", auth.users, balanceCache.invalidated)
	}
}

func TestReliefServiceStopIsIdempotentAndBackgroundWorkHasTimeout(t *testing.T) {
	repo := &reliefRepoStub{autoUsers: []int64{1, 2}, autoErr: context.DeadlineExceeded}
	auth := &reliefInvalidatorStub{}
	svc := NewReliefService(repo, auth, nil)
	t.Cleanup(svc.Stop)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	before := time.Now()
	svc.runAutoRepayOnce(ctx)
	if repo.autoCalls != 1 || !repo.autoDeadline.After(before) || repo.autoDeadline.After(time.Now().Add(45*time.Second)) {
		t.Fatalf("invalid sweep deadline %v", repo.autoDeadline)
	}
	if len(auth.users) != 2 || auth.users[0] != 1 || auth.users[1] != 2 ||
		!auth.deadlines[0].After(before) || !auth.deadlines[0].Equal(auth.deadlines[1]) ||
		auth.deadlines[0].After(time.Now().Add(5*time.Second)) {
		t.Fatalf("expected one bounded cache flush for committed users: %+v", auth)
	}
	svc.Stop()
	svc.Stop()
}

func TestReliefConfigJSONDefaultsAndStrictIntegers(t *testing.T) {
	c := DefaultReliefConfig()
	c.Enabled = true
	c.PrincipalCents = 2000
	c.DailyCapCents = 5000
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ReliefConfig
	if err = json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Enabled != c.Enabled || decoded.PrincipalCents != c.PrincipalCents || decoded.DailyCapCents != c.DailyCapCents {
		t.Fatalf("round trip changed config: got %+v want %+v", decoded, c)
	}
	var partial ReliefConfig
	if err = json.Unmarshal([]byte(`{"enabled":true,"principal_cents":2000}`), &partial); err != nil {
		t.Fatal(err)
	}
	if partial.ThresholdCents != 500 || partial.InterestBps != 500 || partial.TermDays != 7 ||
		partial.CooldownDays != 7 || partial.MinAccountDays != 7 || partial.ReserveCents != 100 {
		t.Fatalf("missing JSON fields did not retain defaults: %+v", partial)
	}
	if err = json.Unmarshal([]byte(`{"threshold_cents":1.5}`), &partial); err == nil {
		t.Fatal("fractional JSON number accepted")
	}
	if err = json.Unmarshal([]byte(`{"threshold_cents":"500"}`), &partial); err == nil {
		t.Fatal("string JSON number accepted")
	}
}

func TestReliefErrorReasonsMatchContract(t *testing.T) {
	tests := []struct {
		err    error
		reason string
	}{
		{ErrReliefRequest, "RELIEF_INVALID_REQUEST"},
		{ErrReliefConfig, "RELIEF_INVALID_CONFIG"},
		{ErrReliefTermsChanged, "RELIEF_TERMS_CHANGED"},
		{ErrReliefDisabled, "RELIEF_DISABLED"},
		{ErrReliefActive, "RELIEF_ACTIVE"},
		{ErrReliefBalance, "RELIEF_BALANCE"},
		{ErrReliefAge, "RELIEF_AGE"},
		{ErrReliefCooldown, "RELIEF_COOLDOWN"},
		{ErrReliefDailyCap, "RELIEF_DAILY_CAP"},
		{ErrReliefNotFound, "RELIEF_NOT_FOUND"},
		{ErrReliefAmount, "RELIEF_AMOUNT"},
		{ErrReliefRequestConflict, "RELIEF_REQUEST_CONFLICT"},
	}
	for _, tc := range tests {
		if got := infraerrors.Reason(tc.err); got != tc.reason {
			t.Fatalf("got %q want %q", got, tc.reason)
		}
	}
}
