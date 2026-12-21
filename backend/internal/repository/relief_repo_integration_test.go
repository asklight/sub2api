package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
)

func reliefTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db := checkinTestDB(t)
	if _, err := db.Exec(`
		ALTER TABLE users
			ADD COLUMN IF NOT EXISTS email TEXT NOT NULL DEFAULT '',
			ADD COLUMN IF NOT EXISTS username TEXT NOT NULL DEFAULT '',
			ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
		UPDATE users
		SET username = 'user' || id,
			email = 'user' || id || '@example.com',
			created_at = '2026-01-01T00:00:00Z'
	`); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("../../migrations/255_relief.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(string(data)); err != nil {
		t.Fatal(err)
	}
	return db
}

func reliefTestNow() time.Time {
	return time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
}

func reliefTestConfig() service.ReliefConfig {
	c := service.DefaultReliefConfig()
	c.Enabled = true
	return c
}

func reliefTestBalance(t *testing.T, db *sql.DB, uid int64) string {
	t.Helper()
	var balance string
	if err := db.QueryRow(`SELECT balance::text FROM users WHERE id=$1`, uid).Scan(&balance); err != nil {
		t.Fatal(err)
	}
	return balance
}

func reliefTestBorrow(t *testing.T, repo service.ReliefRepository, ctx context.Context, uid int64, termsKey string, now time.Time) *service.ReliefTransaction {
	t.Helper()
	tx, err := repo.Borrow(ctx, uid, service.ReliefBorrowRequest{
		RequestID: uuid.NewString(), TermsKey: termsKey, Accepted: true,
	}, now)
	if err != nil {
		t.Fatal(err)
	}
	return tx
}

func TestReliefBorrowRepayReplayAndValidation(t *testing.T) {
	db := reliefTestDB(t)
	repo := NewReliefRepository(db)
	ctx, now := context.Background(), reliefTestNow()
	c := reliefTestConfig()
	if err := repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	termsKey := service.ReliefTermsKey(c)

	if _, err := repo.Borrow(ctx, 2, service.ReliefBorrowRequest{
		RequestID: uuid.NewString(), TermsKey: termsKey, Accepted: false,
	}, now); err != service.ErrReliefRequest {
		t.Fatalf("accepted=false: %v", err)
	}
	if _, err := repo.Borrow(ctx, 2, service.ReliefBorrowRequest{
		RequestID: uuid.NewString(), TermsKey: "stale", Accepted: true,
	}, now); err != service.ErrReliefTermsChanged {
		t.Fatalf("stale terms: %v", err)
	}
	if _, err := repo.Borrow(ctx, 2, service.ReliefBorrowRequest{
		RequestID: uuid.Nil.String(), TermsKey: termsKey, Accepted: true,
	}, now); err != service.ErrReliefRequest {
		t.Fatalf("nil UUID: %v", err)
	}

	borrowKey := uuid.NewString()
	borrowReq := service.ReliefBorrowRequest{RequestID: borrowKey, TermsKey: termsKey, Accepted: true}
	first, err := repo.Borrow(ctx, 2, borrowReq, now)
	if err != nil {
		t.Fatal(err)
	}
	if first.Kind != "borrow" || first.AmountCents != 1000 || first.BalanceAfter != 10 {
		t.Fatalf("unexpected borrow: %+v", first)
	}
	if got := reliefTestBalance(t, db, 2); got != "10.00000000" {
		t.Fatalf("balance after borrow = %s", got)
	}
	replay, err := repo.Borrow(ctx, 2, borrowReq, now.Add(time.Minute))
	if err != nil || replay.ID != first.ID || replay.LoanID != first.LoanID || !replay.CreatedAt.Equal(first.CreatedAt) {
		t.Fatalf("borrow replay: %+v %v", replay, err)
	}
	if got := reliefTestBalance(t, db, 2); got != "10.00000000" {
		t.Fatalf("replay credited again: %s", got)
	}
	if _, err = repo.Borrow(ctx, 2, service.ReliefBorrowRequest{
		RequestID: borrowKey, TermsKey: service.ReliefTermsKey(func() service.ReliefConfig {
			changed := c
			changed.InterestBps = 600
			return changed
		}()), Accepted: true,
	}, now); err != service.ErrReliefRequestConflict {
		t.Fatalf("borrow replay with changed payload: %v", err)
	}
	repayReq := service.ReliefRepayRequest{RequestID: borrowKey, LoanID: first.LoanID, AmountCents: 100}
	if _, err = repo.Repay(ctx, 2, repayReq, now); err != service.ErrReliefRequestConflict {
		t.Fatalf("borrow UUID reused for repay: %v", err)
	}

	if _, err = repo.Repay(ctx, 1, service.ReliefRepayRequest{
		RequestID: uuid.NewString(), LoanID: first.LoanID, AmountCents: 100,
	}, now); err != service.ErrReliefNotFound {
		t.Fatalf("other user repaid loan: %v", err)
	}
	if _, err = repo.Repay(ctx, 2, service.ReliefRepayRequest{
		RequestID: uuid.NewString(), LoanID: first.LoanID, AmountCents: 1051,
	}, now); err != service.ErrReliefAmount {
		t.Fatalf("overpay accepted: %v", err)
	}
	if _, err = repo.Repay(ctx, 2, service.ReliefRepayRequest{
		RequestID: uuid.NewString(), LoanID: first.LoanID, AmountCents: 999999,
	}, now); err != service.ErrReliefAmount {
		t.Fatalf("insufficient balance overpay: %v", err)
	}
	if _, err = repo.Repay(ctx, 2, service.ReliefRepayRequest{
		RequestID: uuid.NewString(), LoanID: first.LoanID, AmountCents: 1001,
	}, now); err != service.ErrReliefAmount {
		t.Fatalf("repayment above available balance: %v", err)
	}

	partialKey := uuid.NewString()
	partialReq := service.ReliefRepayRequest{RequestID: partialKey, LoanID: first.LoanID, AmountCents: 250}
	partial, err := repo.Repay(ctx, 2, partialReq, now)
	if err != nil || partial.Kind != "repay" || partial.AmountCents != 250 || partial.BalanceAfter != 7.5 {
		t.Fatalf("partial repay: %+v %v", partial, err)
	}
	partialReplay, err := repo.Repay(ctx, 2, partialReq, now.Add(time.Minute))
	if err != nil || partialReplay.ID != partial.ID {
		t.Fatalf("repay replay: %+v %v", partialReplay, err)
	}
	if _, err = repo.Repay(ctx, 2, service.ReliefRepayRequest{
		RequestID: partialKey, LoanID: first.LoanID, AmountCents: 251,
	}, now); err != service.ErrReliefRequestConflict {
		t.Fatalf("repay replay changed amount: %v", err)
	}
	if _, err = repo.Borrow(ctx, 2, service.ReliefBorrowRequest{
		RequestID: partialKey, TermsKey: termsKey, Accepted: true,
	}, now); err != service.ErrReliefRequestConflict {
		t.Fatalf("repay UUID reused for borrow: %v", err)
	}

	if err = repo.SaveConfig(ctx, func() service.ReliefConfig {
		disabled := c
		disabled.Enabled = false
		return disabled
	}()); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE users SET balance=10 WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	full, err := repo.Repay(ctx, 2, service.ReliefRepayRequest{
		RequestID: uuid.NewString(), LoanID: first.LoanID, AmountCents: 800,
	}, now.Add(time.Hour))
	if err != nil || full.AmountCents != 800 || full.BalanceAfter != 2 {
		t.Fatalf("full repay after disable: %+v %v", full, err)
	}
	if got := reliefTestBalance(t, db, 2); got != "2.00000000" {
		t.Fatalf("full repay after disable balance: %s", got)
	}
	status, err := repo.Status(ctx, 2, now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if status.Active != nil || status.Reason != "disabled" || status.Eligible {
		t.Fatalf("status after closed/disabled: %+v", status)
	}
	if len(status.Loans) != 1 || status.Loans[0].ClosedAt == nil || status.Loans[0].RemainingCents != 0 {
		t.Fatalf("closed loan snapshot: %+v", status.Loans)
	}
	if len(status.Transactions) != 3 || status.Transactions[0].Kind != "repay" || status.Transactions[1].Kind != "repay" || status.Transactions[2].Kind != "borrow" {
		t.Fatalf("transaction history: %+v", status.Transactions)
	}
}

func TestReliefBalancePrecisionInterestAndEligibilityBoundaries(t *testing.T) {
	db := reliefTestDB(t)
	repo := NewReliefRepository(db)
	ctx, now := context.Background(), reliefTestNow()
	c := reliefTestConfig()
	c.PrincipalCents = 999
	c.InterestBps = 500
	c.CooldownDays = 7
	c.MinAccountDays = 7
	c.DailyCapCents = 10000
	if err := repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE users SET balance = 9.99999999 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE users SET balance = 4.99999999 WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE users SET balance = -0.00000001 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE users SET balance = 1, created_at = $1 WHERE id=4`, now.Add(-7*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	status, err := repo.Status(ctx, 1, now)
	if err != nil {
		t.Fatal(err)
	}
	if status.Balance != 9.99999999 || status.Reason != "balance" || status.InterestCents != 50 || status.TotalCents != 1049 {
		t.Fatalf("precision/balance status: %+v", status)
	}
	status, err = repo.Status(ctx, 2, now)
	if err != nil || !status.Eligible || status.Reason != "" {
		t.Fatalf("below-threshold status: %+v %v", status, err)
	}
	status, err = repo.Status(ctx, 3, now)
	if err != nil || status.Reason != "balance" {
		t.Fatalf("negative balance status: %+v %v", status, err)
	}
	first := reliefTestBorrow(t, repo, ctx, 2, service.ReliefTermsKey(c), now)
	if first.BalanceAfter != 14.98999999 {
		t.Fatalf("8-decimal balance after borrow: %.8f", first.BalanceAfter)
	}
	if got := reliefTestBalance(t, db, 2); got != "14.98999999" {
		t.Fatalf("DB balance after borrow = %s", got)
	}
	var interest int64
	if err = db.QueryRow(`SELECT interest_cents FROM relief_loans WHERE id=$1`, first.LoanID).Scan(&interest); err != nil || interest != 50 {
		t.Fatalf("rounded interest=%d err=%v", interest, err)
	}
	status, err = repo.Status(ctx, 2, now)
	if err != nil || status.Reason != "active" || status.Active == nil || status.Active.RemainingCents != 1049 {
		t.Fatalf("active status: %+v %v", status, err)
	}

	if _, err = db.Exec(`UPDATE users SET created_at=$1 WHERE id=4`, now.Add(-6*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	status, err = repo.Status(ctx, 4, now)
	if err != nil || status.Reason != "age" || status.NextEligibleAt == nil || !status.NextEligibleAt.Equal(now.Add(24*time.Hour)) {
		t.Fatalf("age boundary: %+v %v", status, err)
	}
	if _, err = db.Exec(`UPDATE users SET created_at=$1 WHERE id=4`, now.Add(-7*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	status, err = repo.Status(ctx, 4, now)
	if err != nil || !status.Eligible {
		t.Fatalf("age exactly minimum days: %+v %v", status, err)
	}

	if _, err = db.Exec(`UPDATE users SET balance=10 WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE users SET balance=10.50 WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	closed, err := repo.Repay(ctx, 2, service.ReliefRepayRequest{
		RequestID: uuid.NewString(), LoanID: first.LoanID, AmountCents: 1049,
	}, now.Add(time.Hour))
	if err != nil || closed.BalanceAfter != 0.01 {
		t.Fatalf("full repay: %+v %v", closed, err)
	}
	if got := reliefTestBalance(t, db, 2); got != "0.01000000" {
		t.Fatalf("balance after full repay = %s", got)
	}
	if _, err = db.Exec(`UPDATE users SET balance=1 WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	status, err = repo.Status(ctx, 2, now.Add(time.Hour))
	if err != nil || status.Reason != "cooldown" || status.NextEligibleAt == nil {
		t.Fatalf("cooldown status: %+v %v", status, err)
	}
	if _, err = repo.Borrow(ctx, 2, service.ReliefBorrowRequest{
		RequestID: uuid.NewString(), TermsKey: service.ReliefTermsKey(c), Accepted: true,
	}, now.Add(time.Hour)); err != service.ErrReliefCooldown {
		t.Fatalf("cooldown borrow: %v", err)
	}
	afterCooldown := now.Add(time.Hour).Add(7 * 24 * time.Hour)
	if _, err = db.Exec(`UPDATE users SET created_at=$1 WHERE id=2`, afterCooldown.Add(-7*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	status, err = repo.Status(ctx, 2, afterCooldown)
	if err != nil || !status.Eligible {
		t.Fatalf("cooldown boundary: %+v %v", status, err)
	}
}

func TestReliefConcurrentBorrowDailyCapAndShanghaiDay(t *testing.T) {
	db := reliefTestDB(t)
	repo := NewReliefRepository(db)
	ctx := context.Background()
	c := reliefTestConfig()
	c.PrincipalCents = 1000
	c.DailyCapCents = 3000
	c.MinAccountDays = 0
	if err := repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO users(id,balance,status,username,email,created_at)
		SELECT g,1,'active','u'||g,'u'||g||'@example.com','2026-01-01T00:00:00Z'
		FROM generate_series(5,16) g`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE users SET balance=1 WHERE id IN (1,2,3,4)`); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC)
	termsKey := service.ReliefTermsKey(c)
	var (
		wg        sync.WaitGroup
		successes atomic.Int32
		dailyCaps atomic.Int32
		mu        sync.Mutex
		otherErrs []error
	)
	for uid := int64(1); uid <= 16; uid++ {
		wg.Add(1)
		go func(uid int64) {
			defer wg.Done()
			_, err := repo.Borrow(ctx, uid, service.ReliefBorrowRequest{
				RequestID: uuid.NewString(), TermsKey: termsKey, Accepted: true,
			}, now)
			switch {
			case err == nil:
				successes.Add(1)
			case err == service.ErrReliefDailyCap:
				dailyCaps.Add(1)
			case err == service.ErrReliefBalance:
			default:
				mu.Lock()
				otherErrs = append(otherErrs, err)
				mu.Unlock()
			}
		}(uid)
	}
	wg.Wait()
	if len(otherErrs) != 0 {
		t.Fatalf("unexpected concurrent borrow errors: %v", otherErrs)
	}
	if successes.Load() != 3 || dailyCaps.Load() != 13 {
		t.Fatalf("successes=%d daily_caps=%d", successes.Load(), dailyCaps.Load())
	}
	var issued int64
	if err := db.QueryRow(`SELECT COALESCE(SUM(amount_cents),0) FROM relief_transactions WHERE kind='borrow'`).Scan(&issued); err != nil || issued != 3000 {
		t.Fatalf("issued=%d err=%v", issued, err)
	}
	var nextDayUID int64
	if err := db.QueryRow(`
		UPDATE users SET balance=0, created_at='2026-01-01T00:00:00Z'
		WHERE id=(SELECT min(u.id) FROM users u WHERE NOT EXISTS (SELECT 1 FROM relief_loans l WHERE l.user_id=u.id))
		RETURNING id`).Scan(&nextDayUID); err != nil {
		t.Fatal(err)
	}
	nextShanghaiDay := time.Date(2026, 12, 21, 16, 0, 0, 0, time.UTC)
	nextDayStatus, err := repo.Status(ctx, nextDayUID, nextShanghaiDay)
	if err != nil {
		t.Fatal(err)
	}
	if nextDayStatus.Balance != 0 || !nextDayStatus.Eligible {
		t.Fatalf("next day fixture selection failed: %+v", nextDayStatus)
	}
	beforeMidnight := nextShanghaiDay.Add(-time.Second)
	if status, err := repo.Status(ctx, nextDayUID, beforeMidnight); err != nil || status.Reason != "daily_cap" {
		t.Fatalf("cap before Shanghai midnight: %+v %v", status, err)
	}
	reliefTestBorrow(t, repo, ctx, nextDayUID, termsKey, nextShanghaiDay)
	admin, err := repo.Admin(ctx, 1, 20, "all", nextShanghaiDay)
	if err != nil {
		t.Fatal(err)
	}
	if admin.Stats.IssuedCents != 4000 || admin.Stats.TodayIssuedCents != 1000 {
		t.Fatalf("Shanghai day totals: %+v", admin.Stats)
	}
}

func TestReliefAutoRepayReserveEmptyBalanceAndConcurrentManual(t *testing.T) {
	db := reliefTestDB(t)
	repo := NewReliefRepository(db)
	ctx, now := context.Background(), reliefTestNow()
	c := reliefTestConfig()
	c.PrincipalCents = 1000
	c.ReserveCents = 100
	c.DailyCapCents = 5000
	c.CooldownDays = 0
	c.MinAccountDays = 0
	if err := repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	termsKey := service.ReliefTermsKey(c)
	if _, err := db.Exec(`
		UPDATE users SET balance=0 WHERE id IN (1,2,3);
		UPDATE users SET balance=2.34567891 WHERE id=4`); err != nil {
		t.Fatal(err)
	}
	loan1 := reliefTestBorrow(t, repo, ctx, 1, termsKey, now)
	loan2 := reliefTestBorrow(t, repo, ctx, 2, termsKey, now)
	loan4 := reliefTestBorrow(t, repo, ctx, 4, termsKey, now)
	if _, err := db.Exec(`
		UPDATE users SET balance=12 WHERE id=1;
		UPDATE users SET balance=0 WHERE id=2;
		UPDATE users SET balance=2.34567891 WHERE id=4`); err != nil {
		t.Fatal(err)
	}
	due := now.Add(7 * 24 * time.Hour)
	capped := now.Add(8 * 24 * time.Hour)
	notDue, err := repo.AutoRepay(ctx, due.Add(-time.Second))
	if err != nil || len(notDue) != 0 {
		t.Fatalf("auto repay before due: %v %v", notDue, err)
	}

	processed, err := repo.AutoRepay(ctx, capped)
	if err != nil {
		t.Fatalf("auto repay batch failed: %v", err)
	}
	processedSet := make(map[int64]bool, len(processed))
	for _, uid := range processed {
		processedSet[uid] = true
	}
	if len(processed) != 2 || !processedSet[1] || !processedSet[4] {
		t.Fatalf("processed users = %v", processed)
	}
	empty := reliefTestBalance(t, db, 2)
	if empty != "0.00000000" {
		t.Fatalf("empty balance changed: %s", empty)
	}
	var closed1, closed2, closed4 bool
	if err := db.QueryRow(`SELECT closed_at IS NOT NULL FROM relief_loans WHERE id=$1`, loan1.LoanID).Scan(&closed1); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT closed_at IS NOT NULL FROM relief_loans WHERE id=$1`, loan2.LoanID).Scan(&closed2); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT closed_at IS NOT NULL FROM relief_loans WHERE id=$1`, loan4.LoanID).Scan(&closed4); err != nil {
		t.Fatal(err)
	}
	if !closed1 || closed2 || closed4 {
		t.Fatalf("closed states: %v %v %v", closed1, closed2, closed4)
	}
	if got := reliefTestBalance(t, db, 1); got != "1.50000000" {
		t.Fatalf("user 1 after auto repay: %s", got)
	}
	if got := reliefTestBalance(t, db, 4); got != "1.00567891" {
		t.Fatalf("user 4 reserved cent-floor balance: %s", got)
	}
	amount := int64(0)
	if err := db.QueryRow(`SELECT amount_cents FROM relief_transactions WHERE loan_id=$1 AND kind='auto'`, loan4.LoanID).Scan(&amount); err != nil || amount != 134 {
		t.Fatalf("auto amount=%d err=%v", amount, err)
	}

	// Manual and automatic repayment racing on the same loan must only deduct once.
	if _, err := db.Exec(`UPDATE users SET balance=0 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	loan3 := reliefTestBorrow(t, repo, ctx, 3, termsKey, now)
	if _, err := db.Exec(`UPDATE users SET balance=15 WHERE id=3`); err != nil {
		t.Fatal(err)
	}
	manualKey := uuid.NewString()
	var wg sync.WaitGroup
	var manualErr error
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, manualErr = repo.Repay(ctx, 3, service.ReliefRepayRequest{
			RequestID: manualKey, LoanID: loan3.LoanID, AmountCents: 1050,
		}, capped)
	}()
	go func() {
		defer wg.Done()
		_, _ = repo.AutoRepay(ctx, capped.Add(time.Second))
	}()
	wg.Wait()
	if manualErr != nil && manualErr != service.ErrReliefNotFound {
		t.Fatalf("manual/auto race: %v", manualErr)
	}
	paid := int64(0)
	if err := db.QueryRow(`SELECT paid_cents FROM relief_loans WHERE id=$1`, loan3.LoanID).Scan(&paid); err != nil || paid != 1050 {
		t.Fatalf("loan 3 paid=%d err=%v", paid, err)
	}
	if got := reliefTestBalance(t, db, 3); got != "4.50000000" {
		t.Fatalf("loan 3 balance after race: %s", got)
	}
	var repayCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM relief_transactions WHERE loan_id=$1 AND kind IN ('repay','auto')`, loan3.LoanID).Scan(&repayCount); err != nil || repayCount != 1 {
		t.Fatalf("double deduction count=%d err=%v", repayCount, err)
	}
}

func TestReliefRetriesAndUnfundedOverdueQueue(t *testing.T) {
	db := reliefTestDB(t)
	repo := NewReliefRepository(db)
	ctx, now := context.Background(), reliefTestNow()
	c := reliefTestConfig()
	if err := repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	req := service.ReliefBorrowRequest{RequestID: uuid.NewString(), Accepted: true, TermsKey: service.ReliefTermsKey(c)}
	retry := func(action func() (*service.ReliefTransaction, error)) *service.ReliefTransaction {
		t.Helper()
		receipts := make(chan *service.ReliefTransaction, 8)
		for range cap(receipts) {
			go func() {
				receipt, err := action()
				if err != nil {
					t.Errorf("concurrent retry: %v", err)
				}
				receipts <- receipt
			}()
		}
		first := <-receipts
		for i := 1; i < cap(receipts); i++ {
			if got := <-receipts; first == nil || got == nil || first.ID != got.ID {
				t.Errorf("different receipts: %+v and %+v", first, got)
			}
		}
		if first == nil {
			t.Fatal("no receipt")
		}
		return first
	}
	loan := retry(func() (*service.ReliefTransaction, error) { return repo.Borrow(ctx, 2, req, now) })
	payment := service.ReliefRepayRequest{RequestID: uuid.NewString(), LoanID: loan.LoanID, AmountCents: 885}
	retry(func() (*service.ReliefTransaction, error) { return repo.Repay(ctx, 2, payment, now) })
	if balance := reliefTestBalance(t, db, 2); balance != "1.15000000" {
		t.Fatalf("duplicate credit or debit: %s", balance)
	}
	// More than a batch of older accounts with no usable funds must not block a later loan.
	if _, err := db.Exec(`INSERT INTO users(id,balance) SELECT n,0 FROM generate_series(100,305) n`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		INSERT INTO relief_loans(user_id,request_id,principal_cents,interest_bps,interest_cents,reserve_cents,term_days,created_at,due_at)
		SELECT id,gen_random_uuid(),1000,500,50,100,7,$1::timestamptz-interval '7 days',$1
		FROM users WHERE id>=100`, now); err != nil {
		t.Fatal(err)
	}
	due := now.Add(7 * 24 * time.Hour)
	if ids, err := repo.AutoRepay(ctx, due); err != nil || len(ids) != 1 || ids[0] != 2 {
		t.Fatalf("unexpected collection: %v, %v", ids, err)
	}
	if balance := reliefTestBalance(t, db, 2); balance != "1.00000000" {
		t.Fatalf("expected exact 15-cent collection, got balance %s", balance)
	}
}

func TestReliefAdminSummariesFiltersPaginationAndTamperProtection(t *testing.T) {
	db := reliefTestDB(t)
	repo := NewReliefRepository(db)
	ctx, now := context.Background(), reliefTestNow()
	c := reliefTestConfig()
	c.PrincipalCents = 1000
	c.InterestBps = 500
	c.DailyCapCents = 10000
	c.CooldownDays = 0
	c.MinAccountDays = 0
	if err := repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	termsKey := service.ReliefTermsKey(c)
	if _, err := db.Exec(`
		INSERT INTO users(id,balance,status,username,email,created_at)
		VALUES (20,0,'active','alice','alice@example.com','2026-01-01T00:00:00Z'),
		       (21,0,'active','bob','bob@example.com','2026-01-01T00:00:00Z'),
		       (22,0,'active','carol','carol@example.com','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	loan1 := reliefTestBorrow(t, repo, ctx, 20, termsKey, now.Add(-48*time.Hour))
	loan2 := reliefTestBorrow(t, repo, ctx, 21, termsKey, now.Add(-24*time.Hour))
	loan3 := reliefTestBorrow(t, repo, ctx, 22, termsKey, now.Add(-1*time.Hour))
	if _, err := db.Exec(`UPDATE users SET balance=20 WHERE id IN (20,21,22)`); err != nil {
		t.Fatal(err)
	}
	// First loan: repay 1000 principal, then 50 interest. Second: repay 400
	// (principal-first, so no interest received yet). Third remains open.
	if _, err := repo.Repay(ctx, 20, service.ReliefRepayRequest{RequestID: uuid.NewString(), LoanID: loan1.LoanID, AmountCents: 1000}, now.Add(-40*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Repay(ctx, 20, service.ReliefRepayRequest{RequestID: uuid.NewString(), LoanID: loan1.LoanID, AmountCents: 50}, now.Add(-39*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Repay(ctx, 21, service.ReliefRepayRequest{RequestID: uuid.NewString(), LoanID: loan2.LoanID, AmountCents: 400}, now.Add(-20*time.Hour)); err != nil {
		t.Fatal(err)
	}
	overdueAt := now.Add(8 * 24 * time.Hour)
	admin, err := repo.Admin(ctx, 1, 2, "all", overdueAt)
	if err != nil {
		t.Fatal(err)
	}
	if admin.Total != 3 || len(admin.Items) != 2 || admin.Items[0].ID != loan3.LoanID || admin.Items[0].Username != "carol" || admin.Items[0].Email != "carol@example.com" {
		t.Fatalf("admin all page 1: %+v", admin)
	}
	stats := admin.Stats
	if stats.ActiveCount != 2 || stats.OverdueCount != 2 || stats.IssuedCents != 3000 ||
		stats.RepaidCents != 1450 || stats.InterestReceivedCents != 50 || stats.OutstandingCents != 1700 {
		t.Fatalf("admin stats: %+v", stats)
	}
	if !admin.Items[0].Overdue || !admin.Items[1].Overdue {
		t.Fatalf("overdue flags at overdueAt: %+v", admin.Items)
	}
	admin, err = repo.Admin(ctx, 2, 2, "all", overdueAt)
	if err != nil || admin.Total != 3 || len(admin.Items) != 1 || admin.Items[0].ID != loan1.LoanID || admin.Items[0].Username != "alice" {
		t.Fatalf("admin all page 2: %+v %v", admin, err)
	}
	for _, tc := range []struct {
		filter string
		total  int64
	}{
		{"active", 2},
		{"overdue", 2},
		{"closed", 1},
	} {
		admin, err = repo.Admin(ctx, 1, 20, tc.filter, overdueAt)
		if err != nil || admin.Total != tc.total || len(admin.Items) != int(tc.total) {
			t.Fatalf("filter %s: %+v %v", tc.filter, admin, err)
		}
	}
	beforeDue, err := repo.Admin(ctx, 1, 20, "overdue", now)
	if err != nil || beforeDue.Total != 0 {
		t.Fatalf("overdue before due: %+v %v", beforeDue, err)
	}

	// Invalid values cannot be written through config save, and DB constraints
	// reject tampered loans/transactions without changing user balance.
	bad := c
	bad.ThresholdCents = 0
	if err = repo.SaveConfig(ctx, bad); err != service.ErrReliefConfig {
		t.Fatalf("invalid config save: %v", err)
	}
	if _, err = db.Exec(`UPDATE relief_loans SET principal_cents=0 WHERE id=$1`, loan2.LoanID); err == nil {
		t.Fatal("tampered principal update succeeded")
	}
	if _, err = db.Exec(`UPDATE relief_loans SET paid_cents=paid_cents+1 WHERE id=$1`, loan1.LoanID); err == nil {
		t.Fatal("tampered closed loan payment update succeeded")
	}
	if _, err = db.Exec(`UPDATE relief_transactions SET balance_after=-1 WHERE loan_id=$1`, loan2.LoanID); err == nil {
		t.Fatal("tampered transaction balance update succeeded")
	}
	if got := reliefTestBalance(t, db, 21); got != "16.00000000" {
		t.Fatalf("balance after tamper attempts: %s", got)
	}
	raw, err := json.Marshal(admin)
	if err != nil || len(raw) == 0 {
		t.Fatalf("admin marshal: %v", err)
	}
}

func TestReliefClosedLoanInvalidLoanAndIdempotentFullRepay(t *testing.T) {
	db := reliefTestDB(t)
	repo := NewReliefRepository(db)
	ctx, now := context.Background(), reliefTestNow()
	c := reliefTestConfig()
	c.MinAccountDays = 0
	if err := repo.SaveConfig(ctx, c); err != nil {
		t.Fatal(err)
	}
	loan := reliefTestBorrow(t, repo, ctx, 2, service.ReliefTermsKey(c), now)
	if _, err := db.Exec(`UPDATE users SET balance=10.50 WHERE id=2`); err != nil {
		t.Fatal(err)
	}
	key := uuid.NewString()
	paid, err := repo.Repay(ctx, 2, service.ReliefRepayRequest{
		RequestID: key, LoanID: loan.LoanID, AmountCents: 1050,
	}, now)
	if err != nil || paid.AmountCents != 1050 || paid.BalanceAfter != 0 {
		t.Fatalf("full repay: %+v %v", paid, err)
	}
	replay, err := repo.Repay(ctx, 2, service.ReliefRepayRequest{
		RequestID: key, LoanID: loan.LoanID, AmountCents: 1050,
	}, now.Add(time.Minute))
	if err != nil || replay.ID != paid.ID || replay.BalanceAfter != paid.BalanceAfter {
		t.Fatalf("full repay replay: %+v %v", replay, err)
	}
	if _, err = repo.Repay(ctx, 2, service.ReliefRepayRequest{
		RequestID: uuid.NewString(), LoanID: loan.LoanID, AmountCents: 1,
	}, now); err != service.ErrReliefNotFound {
		t.Fatalf("repay closed loan: %v", err)
	}
	if _, err = repo.Repay(ctx, 2, service.ReliefRepayRequest{
		RequestID: uuid.NewString(), LoanID: 999999, AmountCents: 1,
	}, now); err != service.ErrReliefNotFound {
		t.Fatalf("repay missing loan: %v", err)
	}
	status, err := repo.Status(ctx, 2, now)
	if err != nil || status.Active != nil || status.Reason != "cooldown" {
		t.Fatalf("status after full repay: %+v %v", status, err)
	}
}
