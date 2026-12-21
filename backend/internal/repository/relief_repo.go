package repository

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
)

type reliefRepository struct{ db *sql.DB }

func NewReliefRepository(db *sql.DB) service.ReliefRepository {
	return &reliefRepository{db: db}
}

type reliefScanner interface {
	Scan(...any) error
}

const reliefLoanColumns = `id,user_id,principal_cents,interest_bps,interest_cents,paid_cents,remaining_cents,reserve_cents,created_at,due_at,closed_at`
const reliefTransactionColumns = `id,loan_id,kind,amount_cents,balance_after,created_at`

func scanReliefLoan(scanner reliefScanner, now time.Time) (*service.ReliefLoan, error) {
	loan := new(service.ReliefLoan)
	err := scanner.Scan(
		&loan.ID,
		&loan.UserID,
		&loan.PrincipalCents,
		&loan.InterestBps,
		&loan.InterestCents,
		&loan.PaidCents,
		&loan.RemainingCents,
		&loan.ReserveCents,
		&loan.CreatedAt,
		&loan.DueAt,
		&loan.ClosedAt,
	)
	if err != nil {
		return nil, err
	}
	loan.Overdue = loan.ClosedAt == nil && !now.Before(loan.DueAt)
	return loan, nil
}

func scanReliefAdminLoan(scanner reliefScanner, now time.Time) (*service.ReliefAdminLoan, error) {
	var item service.ReliefAdminLoan
	err := scanner.Scan(
		&item.ID,
		&item.UserID,
		&item.PrincipalCents,
		&item.InterestBps,
		&item.InterestCents,
		&item.PaidCents,
		&item.RemainingCents,
		&item.ReserveCents,
		&item.CreatedAt,
		&item.DueAt,
		&item.ClosedAt,
		&item.Username,
		&item.Email,
	)
	if err != nil {
		return nil, err
	}
	item.Overdue = item.ClosedAt == nil && !now.Before(item.DueAt)
	return &item, nil
}

func scanReliefTransaction(scanner reliefScanner) (*service.ReliefTransaction, error) {
	tx := new(service.ReliefTransaction)
	err := scanner.Scan(&tx.ID, &tx.LoanID, &tx.Kind, &tx.AmountCents, &tx.BalanceAfter, &tx.CreatedAt)
	return tx, err
}

func (r *reliefRepository) config(ctx context.Context) (service.ReliefConfig, error) {
	var c service.ReliefConfig
	err := r.db.QueryRowContext(ctx, `
		SELECT enabled,threshold_cents,principal_cents,interest_bps,term_days,cooldown_days,min_account_days,daily_cap_cents,reserve_cents
		FROM relief_settings WHERE id=1`).
		Scan(&c.Enabled, &c.ThresholdCents, &c.PrincipalCents, &c.InterestBps, &c.TermDays, &c.CooldownDays, &c.MinAccountDays, &c.DailyCapCents, &c.ReserveCents)
	if errors.Is(err, sql.ErrNoRows) {
		if _, insertErr := r.db.ExecContext(ctx, `INSERT INTO relief_settings(id) VALUES(1) ON CONFLICT DO NOTHING`); insertErr != nil {
			return c, insertErr
		}
		err = r.db.QueryRowContext(ctx, `
			SELECT enabled,threshold_cents,principal_cents,interest_bps,term_days,cooldown_days,min_account_days,daily_cap_cents,reserve_cents
			FROM relief_settings WHERE id=1`).
			Scan(&c.Enabled, &c.ThresholdCents, &c.PrincipalCents, &c.InterestBps, &c.TermDays, &c.CooldownDays, &c.MinAccountDays, &c.DailyCapCents, &c.ReserveCents)
	}
	if err != nil {
		return c, err
	}
	return c, c.Validate()
}

func (r *reliefRepository) SaveConfig(ctx context.Context, c service.ReliefConfig) error {
	if err := c.Validate(); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO relief_settings(
			id,enabled,threshold_cents,principal_cents,interest_bps,term_days,cooldown_days,min_account_days,daily_cap_cents,reserve_cents
		) VALUES(1,$1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (id) DO UPDATE SET
			enabled=EXCLUDED.enabled,
			threshold_cents=EXCLUDED.threshold_cents,
			principal_cents=EXCLUDED.principal_cents,
			interest_bps=EXCLUDED.interest_bps,
			term_days=EXCLUDED.term_days,
			cooldown_days=EXCLUDED.cooldown_days,
			min_account_days=EXCLUDED.min_account_days,
			daily_cap_cents=EXCLUDED.daily_cap_cents,
			reserve_cents=EXCLUDED.reserve_cents,
			updated_at=NOW()`,
		c.Enabled, c.ThresholdCents, c.PrincipalCents, c.InterestBps, c.TermDays, c.CooldownDays, c.MinAccountDays, c.DailyCapCents, c.ReserveCents,
	)
	return err
}

func reliefConfigFromTx(ctx context.Context, tx *sql.Tx) (service.ReliefConfig, error) {
	var c service.ReliefConfig
	err := tx.QueryRowContext(ctx, `
		SELECT enabled,threshold_cents,principal_cents,interest_bps,term_days,cooldown_days,min_account_days,daily_cap_cents,reserve_cents
		FROM relief_settings WHERE id=1 FOR UPDATE`).
		Scan(&c.Enabled, &c.ThresholdCents, &c.PrincipalCents, &c.InterestBps, &c.TermDays, &c.CooldownDays, &c.MinAccountDays, &c.DailyCapCents, &c.ReserveCents)
	if err != nil {
		return c, err
	}
	return c, c.Validate()
}

func reliefBorrowHash(req service.ReliefBorrowRequest) []byte {
	return service.ReliefRequestHash("borrow", req.TermsKey, "accepted")
}

func reliefRepayHash(kind string, req service.ReliefRepayRequest) []byte {
	return service.ReliefRequestHash(kind, fmt.Sprintf("%d", req.LoanID), fmt.Sprintf("%d", req.AmountCents))
}

func reliefReplay(ctx context.Context, queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, uid int64, key string) (*service.ReliefTransaction, []byte, error) {
	var tx service.ReliefTransaction
	var hash []byte
	err := queryer.QueryRowContext(ctx, `
		SELECT id,loan_id,kind,amount_cents,balance_after,created_at,payload_hash
		FROM relief_transactions WHERE user_id=$1 AND request_id=$2::uuid FOR UPDATE`, uid, key).
		Scan(&tx.ID, &tx.LoanID, &tx.Kind, &tx.AmountCents, &tx.BalanceAfter, &tx.CreatedAt, &hash)
	if err != nil {
		return nil, nil, err
	}
	return &tx, hash, nil
}

func reliefReplayOrConflict(ctx context.Context, queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, uid int64, key, kind string, hash []byte) (*service.ReliefTransaction, bool, error) {
	tx, existingHash, err := reliefReplay(ctx, queryer, uid, key)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	if tx.Kind != kind || !bytes.Equal(existingHash, hash) {
		return nil, false, service.ErrReliefRequestConflict
	}
	return tx, true, nil
}

// All balance changes take the same user lock before checking the receipt or loan.
func lockReliefUser(ctx context.Context, tx *sql.Tx, uid int64) (time.Time, error) {
	var createdAt time.Time
	err := tx.QueryRowContext(ctx, `
		SELECT created_at FROM users
		WHERE id=$1 AND deleted_at IS NULL AND status='active'
		FOR UPDATE`, uid).Scan(&createdAt)
	return createdAt, err
}

func reliefBalance(ctx context.Context, tx *sql.Tx, uid int64, deltaCents int64, insufficientErr error) (string, float64, error) {
	var balanceText string
	err := tx.QueryRowContext(ctx, `
		UPDATE users
		SET balance=balance+($2::bigint::numeric / 100),updated_at=NOW()
		WHERE id=$1 AND deleted_at IS NULL AND balance+($2::bigint::numeric / 100)>=0
		RETURNING balance::text`, uid, deltaCents).Scan(&balanceText)
	if errors.Is(err, sql.ErrNoRows) {
		return "", 0, insufficientErr
	}
	if err != nil {
		return "", 0, err
	}
	parsed, parseErr := strconv.ParseFloat(balanceText, 64)
	return balanceText, parsed, parseErr
}

func (r *reliefRepository) Status(ctx context.Context, uid int64, now time.Time) (*service.ReliefStatus, error) {
	c, err := r.config(ctx)
	if err != nil {
		return nil, err
	}
	interestCents, totalCents := c.Quote()
	status := &service.ReliefStatus{
		Config:        c,
		InterestCents: interestCents,
		TotalCents:    totalCents,
		TermsKey:      service.ReliefTermsKey(c),
		Loans:         make([]service.ReliefLoan, 0, 10),
		Transactions:  make([]service.ReliefTransaction, 0, 20),
	}

	var (
		balanceText      string
		userStatus       string
		userCreatedAt    time.Time
		thresholdReached bool
	)
	err = r.db.QueryRowContext(ctx, `
		SELECT balance::text,status,created_at,balance<0 OR balance>=($2::bigint::numeric/100)
		FROM users WHERE id=$1 AND deleted_at IS NULL`, uid, c.ThresholdCents).
		Scan(&balanceText, &userStatus, &userCreatedAt, &thresholdReached)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	status.Balance, err = strconv.ParseFloat(balanceText, 64)
	if err != nil {
		return nil, err
	}

	active, err := scanReliefLoan(r.db.QueryRowContext(ctx, `
		SELECT `+reliefLoanColumns+`
		FROM relief_loans WHERE user_id=$1 AND closed_at IS NULL`, uid), now)
	if errors.Is(err, sql.ErrNoRows) {
		active = nil
	} else if err != nil {
		return nil, err
	}
	status.Active = active

	loanRows, err := r.db.QueryContext(ctx, `
		SELECT `+reliefLoanColumns+`
		FROM relief_loans WHERE user_id=$1 ORDER BY id DESC LIMIT 10`, uid)
	if err != nil {
		return nil, err
	}
	for loanRows.Next() {
		loan, scanErr := scanReliefLoan(loanRows, now)
		if scanErr != nil {
			loanRows.Close()
			return nil, scanErr
		}
		status.Loans = append(status.Loans, *loan)
	}
	if err = loanRows.Err(); err != nil {
		loanRows.Close()
		return nil, err
	}
	loanRows.Close()

	transactionRows, err := r.db.QueryContext(ctx, `
		SELECT `+reliefTransactionColumns+`
		FROM relief_transactions WHERE user_id=$1 ORDER BY id DESC LIMIT 20`, uid)
	if err != nil {
		return nil, err
	}
	for transactionRows.Next() {
		item, scanErr := scanReliefTransaction(transactionRows)
		if scanErr != nil {
			transactionRows.Close()
			return nil, scanErr
		}
		status.Transactions = append(status.Transactions, *item)
	}
	if err = transactionRows.Err(); err != nil {
		transactionRows.Close()
		return nil, err
	}
	transactionRows.Close()

	status.Reason, status.NextEligibleAt, err = r.ineligibility(ctx, uid, c, userStatus, userCreatedAt, thresholdReached, active != nil, now)
	if err != nil {
		return nil, err
	}
	status.Eligible = status.Reason == ""
	return status, nil
}

func (r *reliefRepository) ineligibility(
	ctx context.Context,
	uid int64,
	c service.ReliefConfig,
	userStatus string,
	userCreatedAt time.Time,
	thresholdReached bool,
	hasActive bool,
	now time.Time,
) (string, *time.Time, error) {
	if !c.Enabled || userStatus != "active" {
		return "disabled", nil, nil
	}
	if hasActive {
		return "active", nil, nil
	}
	if thresholdReached {
		return "balance", nil, nil
	}
	ageAt := userCreatedAt.Add(time.Duration(c.MinAccountDays) * 24 * time.Hour)
	if now.Before(ageAt) {
		return "age", &ageAt, nil
	}
	var lastClosed sql.NullTime
	if err := r.db.QueryRowContext(ctx, `
		SELECT MAX(closed_at) FROM relief_loans WHERE user_id=$1 AND closed_at IS NOT NULL`, uid).Scan(&lastClosed); err != nil {
		return "", nil, err
	}
	if lastClosed.Valid {
		cooldownAt := lastClosed.Time.Add(time.Duration(c.CooldownDays) * 24 * time.Hour)
		if now.Before(cooldownAt) {
			return "cooldown", &cooldownAt, nil
		}
	}
	issued, err := reliefIssuedSince(r.db, ctx, service.ReliefDayStart(now), service.ReliefDayEnd(now))
	if err != nil {
		return "", nil, err
	}
	if issued+c.PrincipalCents > c.DailyCapCents {
		next := service.ReliefDayEnd(now)
		return "daily_cap", &next, nil
	}
	return "", nil, nil
}

type reliefQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func reliefIssuedSince(queryer reliefQueryer, ctx context.Context, start, end time.Time) (int64, error) {
	var issued int64
	err := queryer.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount_cents),0)
		FROM relief_transactions
		WHERE kind='borrow' AND created_at>=$1 AND created_at<$2`, start, end).Scan(&issued)
	return issued, err
}

func (r *reliefRepository) Borrow(ctx context.Context, uid int64, req service.ReliefBorrowRequest, now time.Time) (*service.ReliefTransaction, error) {
	requestID, err := uuid.Parse(req.RequestID)
	if err != nil || requestID == uuid.Nil || !req.Accepted || req.TermsKey == "" {
		return nil, service.ErrReliefRequest
	}
	key := requestID.String()
	hash := reliefBorrowHash(req)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	userCreatedAt, err := lockReliefUser(ctx, tx, uid)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	// Resolve a retry before checking any terms that may have changed since issuance.
	if replay, found, err := reliefReplayOrConflict(ctx, tx, uid, key, "borrow", hash); err != nil || found {
		if found && err == nil {
			err = tx.Commit()
		}
		return replay, err
	}

	c, err := reliefConfigFromTx(ctx, tx)
	if err != nil {
		return nil, err
	}
	if !c.Enabled {
		return nil, service.ErrReliefDisabled
	}
	if req.TermsKey != service.ReliefTermsKey(c) {
		return nil, service.ErrReliefTermsChanged
	}
	if err = c.Validate(); err != nil {
		return nil, err
	}
	var hasActive bool
	if err = tx.QueryRowContext(ctx, `
		SELECT EXISTS(SELECT 1 FROM relief_loans WHERE user_id=$1 AND closed_at IS NULL)`, uid).Scan(&hasActive); err != nil {
		return nil, err
	}
	if hasActive {
		return nil, service.ErrReliefActive
	}
	var thresholdReached bool
	err = tx.QueryRowContext(ctx, `
		SELECT balance<0 OR balance>=($2::bigint::numeric/100) FROM users WHERE id=$1`, uid, c.ThresholdCents).Scan(&thresholdReached)
	if err != nil {
		return nil, err
	}
	if thresholdReached {
		return nil, service.ErrReliefBalance
	}
	if now.Before(userCreatedAt.Add(time.Duration(c.MinAccountDays) * 24 * time.Hour)) {
		return nil, service.ErrReliefAge
	}
	var lastClosed sql.NullTime
	if err = tx.QueryRowContext(ctx, `
		SELECT MAX(closed_at) FROM relief_loans WHERE user_id=$1 AND closed_at IS NOT NULL`, uid).Scan(&lastClosed); err != nil {
		return nil, err
	}
	if lastClosed.Valid && now.Before(lastClosed.Time.Add(time.Duration(c.CooldownDays)*24*time.Hour)) {
		return nil, service.ErrReliefCooldown
	}

	// The settings row is locked above, and this is a separate statement, so
	// concurrent site-wide borrowing is serialized and can never exceed the cap.
	issued, err := reliefIssuedSince(tx, ctx, service.ReliefDayStart(now), service.ReliefDayEnd(now))
	if err != nil {
		return nil, err
	}
	if issued+c.PrincipalCents > c.DailyCapCents {
		return nil, service.ErrReliefDailyCap
	}

	interestCents := service.ReliefInterestCents(c.PrincipalCents, c.InterestBps)
	newBalanceText, newBalance, err := reliefBalance(ctx, tx, uid, c.PrincipalCents, service.ErrReliefBalance)
	if err != nil {
		return nil, err
	}
	var loanID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO relief_loans(
			user_id,request_id,principal_cents,interest_bps,interest_cents,paid_cents,reserve_cents,term_days,created_at,due_at
		) VALUES($1,$2::uuid,$3,$4,$5,0,$6,$7,$8,$9)
		RETURNING id`,
		uid, key, c.PrincipalCents, c.InterestBps, interestCents, c.ReserveCents, c.TermDays, now,
		now.Add(time.Duration(c.TermDays)*24*time.Hour),
	).Scan(&loanID)
	if isUniqueViolation(err) {
		return nil, service.ErrReliefRequestConflict
	}
	if err != nil {
		return nil, err
	}
	var transactionID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO relief_transactions(
			user_id,request_id,loan_id,kind,amount_cents,balance_after,payload_hash,created_at
		) VALUES($1,$2::uuid,$3,'borrow',$4,$5,$6,$7)
		RETURNING id`,
		uid, key, loanID, c.PrincipalCents, newBalanceText, hash, now,
	).Scan(&transactionID)
	if isUniqueViolation(err) {
		return nil, service.ErrReliefRequestConflict
	}
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &service.ReliefTransaction{
		ID: transactionID, LoanID: loanID, Kind: "borrow", AmountCents: c.PrincipalCents, BalanceAfter: newBalance, CreatedAt: now,
	}, nil
}

func (r *reliefRepository) Repay(ctx context.Context, uid int64, req service.ReliefRepayRequest, now time.Time) (*service.ReliefTransaction, error) {
	requestID, err := uuid.Parse(req.RequestID)
	if err != nil || requestID == uuid.Nil || req.LoanID <= 0 || req.AmountCents <= 0 {
		return nil, service.ErrReliefRequest
	}
	key := requestID.String()
	hash := reliefRepayHash("repay", req)

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err = lockReliefUser(ctx, tx, uid); errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserNotFound
	} else if err != nil {
		return nil, err
	}
	if replay, found, err := reliefReplayOrConflict(ctx, tx, uid, key, "repay", hash); err != nil || found {
		if found && err == nil {
			err = tx.Commit()
		}
		return replay, err
	}

	var paidCents, remainingCents int64
	err = tx.QueryRowContext(ctx, `
		SELECT paid_cents,remaining_cents
		FROM relief_loans
		WHERE id=$1 AND user_id=$2 AND closed_at IS NULL
		FOR UPDATE`, req.LoanID, uid).Scan(&paidCents, &remainingCents)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrReliefNotFound
	}
	if err != nil {
		return nil, err
	}
	if req.AmountCents > remainingCents {
		return nil, service.ErrReliefAmount
	}
	newBalanceText, newBalance, err := reliefBalance(ctx, tx, uid, -req.AmountCents, service.ErrReliefAmount)
	if err != nil {
		return nil, err
	}
	newPaid := paidCents + req.AmountCents
	var closedAt any
	if req.AmountCents == remainingCents {
		closedAt = now
	}
	if _, err = tx.ExecContext(ctx, `
		UPDATE relief_loans SET paid_cents=$2,closed_at=COALESCE($3::timestamptz,closed_at)
		WHERE id=$1`, req.LoanID, newPaid, closedAt); err != nil {
		return nil, err
	}
	var transactionID int64
	err = tx.QueryRowContext(ctx, `
		INSERT INTO relief_transactions(
			user_id,request_id,loan_id,kind,amount_cents,balance_after,payload_hash,created_at
		) VALUES($1,$2::uuid,$3,'repay',$4,$5,$6,$7)
		RETURNING id`,
		uid, key, req.LoanID, req.AmountCents, newBalanceText, hash, now,
	).Scan(&transactionID)
	if isUniqueViolation(err) {
		return nil, service.ErrReliefRequestConflict
	}
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &service.ReliefTransaction{
		ID: transactionID, LoanID: req.LoanID, Kind: "repay", AmountCents: req.AmountCents, BalanceAfter: newBalance, CreatedAt: now,
	}, nil
}

func (r *reliefRepository) AutoRepay(ctx context.Context, now time.Time) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT l.user_id
		FROM relief_loans l JOIN users u ON u.id=l.user_id
		WHERE l.closed_at IS NULL AND l.due_at<=$1
		  AND u.deleted_at IS NULL AND u.status='active'
		  AND u.balance*100 >= l.reserve_cents+1
		ORDER BY l.due_at,l.id
		LIMIT 200`, now)
	if err != nil {
		return nil, err
	}
	var users []int64
	for rows.Next() {
		var uid int64
		if err = rows.Scan(&uid); err != nil {
			rows.Close()
			return nil, err
		}
		users = append(users, uid)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	processed := make([]int64, 0, len(users))
	var firstErr error
	for _, uid := range users {
		paid, err := r.autoRepayUser(ctx, uid, now)
		if err != nil {
			if ctx.Err() != nil {
				return processed, ctx.Err()
			}
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if paid {
			processed = append(processed, uid)
		}
	}
	return processed, firstErr
}

func (r *reliefRepository) autoRepayUser(ctx context.Context, uid int64, now time.Time) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	if _, err = lockReliefUser(ctx, tx, uid); errors.Is(err, sql.ErrNoRows) {
		return false, nil
	} else if err != nil {
		return false, err
	}

	var loanID, remainingCents, reserveCents int64
	err = tx.QueryRowContext(ctx, `
		SELECT id,remaining_cents,reserve_cents
		FROM relief_loans
		WHERE user_id=$1 AND closed_at IS NULL AND due_at<=$2
		ORDER BY due_at,id
		LIMIT 1
		FOR UPDATE`, uid, now).Scan(&loanID, &remainingCents, &reserveCents)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var usableCents int64
	err = tx.QueryRowContext(ctx, `
		SELECT FLOOR(balance*100)::bigint-$2
		FROM users WHERE id=$1`, uid, reserveCents).Scan(&usableCents)
	if err != nil {
		return false, err
	}
	if usableCents <= 0 {
		return false, nil
	}
	amount := min(usableCents, remainingCents)
	newBalanceText, _, err := reliefBalance(ctx, tx, uid, -amount, service.ErrReliefBalance)
	if err != nil {
		return false, err
	}
	var closedAt any
	if amount == remainingCents {
		closedAt = now
	}
	if _, err = tx.ExecContext(ctx, `
		UPDATE relief_loans SET paid_cents=paid_cents+$2,closed_at=COALESCE($3::timestamptz,closed_at)
		WHERE id=$1`, loanID, amount, closedAt); err != nil {
		return false, err
	}
	req := service.ReliefRepayRequest{RequestID: uuid.NewString(), LoanID: loanID, AmountCents: amount}
	hash := reliefRepayHash("auto", req)
	if _, err = tx.ExecContext(ctx, `
		INSERT INTO relief_transactions(
			user_id,request_id,loan_id,kind,amount_cents,balance_after,payload_hash,created_at
		) VALUES($1,$2::uuid,$3,'auto',$4,$5,$6,$7)`,
		uid, req.RequestID, loanID, amount, newBalanceText, hash, now); err != nil {
		return false, err
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (r *reliefRepository) Admin(ctx context.Context, page, pageSize int, filter string, now time.Time) (*service.ReliefAdmin, error) {
	offset, err := service.ReliefPageOffset(page, pageSize)
	if err != nil {
		return nil, err
	}
	c, err := r.config(ctx)
	if err != nil {
		return nil, err
	}
	out := &service.ReliefAdmin{
		Config: c,
		Items:  make([]service.ReliefAdminLoan, 0),
	}
	todayIssued, err := reliefIssuedSince(r.db, ctx, service.ReliefDayStart(now), service.ReliefDayEnd(now))
	if err != nil {
		return nil, err
	}
	err = r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE closed_at IS NULL),
			COUNT(*) FILTER (WHERE closed_at IS NULL AND due_at<=$1),
			COALESCE(SUM(principal_cents),0),
			COALESCE(SUM(paid_cents),0),
			COALESCE(SUM(GREATEST(paid_cents-principal_cents,0)),0),
			COALESCE(SUM(remaining_cents) FILTER (WHERE closed_at IS NULL),0)
		FROM relief_loans`, now).
		Scan(
			&out.Stats.ActiveCount,
			&out.Stats.OverdueCount,
			&out.Stats.IssuedCents,
			&out.Stats.RepaidCents,
			&out.Stats.InterestReceivedCents,
			&out.Stats.OutstandingCents,
		)
	if err != nil {
		return nil, err
	}
	out.Stats.TodayIssuedCents = todayIssued

	where := `TRUE`
	switch filter {
	case "", "all":
	case "active":
		where = `l.closed_at IS NULL`
	case "overdue":
		where = `l.closed_at IS NULL AND l.due_at<=$1`
	case "closed":
		where = `l.closed_at IS NOT NULL`
	default:
		return nil, service.ErrReliefRequest
	}
	countQuery := `SELECT COUNT(*) FROM relief_loans l WHERE ` + where
	var countArgs []any
	if filter == "overdue" {
		countArgs = []any{now}
	}
	if err = r.db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&out.Total); err != nil {
		return nil, err
	}

	query := `SELECT l.id,l.user_id,l.principal_cents,l.interest_bps,l.interest_cents,l.paid_cents,l.remaining_cents,l.reserve_cents,l.created_at,l.due_at,l.closed_at,COALESCE(u.username,''),COALESCE(u.email,'') FROM relief_loans l LEFT JOIN users u ON u.id=l.user_id WHERE ` + where + ` ORDER BY l.id DESC`
	var args []any
	if filter != "overdue" {
		query += ` LIMIT $1 OFFSET $2`
		args = []any{pageSize, offset}
	} else {
		query += ` LIMIT $2 OFFSET $3`
		args = []any{now, pageSize, offset}
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		item, scanErr := scanReliefAdminLoan(rows, now)
		if scanErr != nil {
			return nil, scanErr
		}
		out.Items = append(out.Items, *item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
