package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

type checkinRepository struct{ db *sql.DB }

func NewCheckinRepository(db *sql.DB) service.CheckinRepository { return &checkinRepository{db: db} }

type checkinScanner interface{ Scan(...any) error }

func scanCheckin(s checkinScanner) (*service.CheckinRecord, error) {
	r := new(service.CheckinRecord)
	err := s.Scan(&r.Date, &r.CheckinType, &r.RewardAmount, &r.BetAmount, &r.Multiplier, &r.BalanceAfter, &r.StreakDays, &r.CreatedAt)
	return r, err
}

const checkinColumns = `checkin_date::text,checkin_type,reward_amount,bet_amount,multiplier,balance_after,streak_days,created_at`

func (r *checkinRepository) Config(ctx context.Context) (service.CheckinConfig, error) {
	var c service.CheckinConfig
	err := r.db.QueryRowContext(ctx, `SELECT enabled,luck_enabled,min_reward,max_reward,min_multiplier,max_multiplier FROM checkin_settings WHERE id=1`).Scan(&c.Enabled, &c.LuckEnabled, &c.MinReward, &c.MaxReward, &c.MinMultiplier, &c.MaxMultiplier)
	return c, err
}
func (r *checkinRepository) SaveConfig(ctx context.Context, c service.CheckinConfig) error {
	if err := c.Validate(); err != nil {
		return err
	}
	_, err := r.db.ExecContext(ctx, `UPDATE checkin_settings SET enabled=$1,luck_enabled=$2,min_reward=$3,max_reward=$4,min_multiplier=$5,max_multiplier=$6,updated_at=NOW() WHERE id=1`, c.Enabled, c.LuckEnabled, c.MinReward, c.MaxReward, c.MinMultiplier, c.MaxMultiplier)
	return err
}
func (r *checkinRepository) Status(ctx context.Context, uid int64, today string) (*service.CheckinStatus, error) {
	c, err := r.Config(ctx)
	if err != nil {
		return nil, err
	}
	s := &service.CheckinStatus{CheckinConfig: c, Today: today, Timezone: "Asia/Shanghai", CanCheckin: c.Enabled || c.LuckEnabled}
	err = r.db.QueryRowContext(ctx, `SELECT balance,concurrency FROM users WHERE id=$1 AND deleted_at IS NULL`, uid).Scan(&s.Balance, &s.Concurrency)
	if err != nil {
		return nil, err
	}
	last, err := scanCheckin(r.db.QueryRowContext(ctx, `SELECT `+checkinColumns+` FROM user_checkins WHERE user_id=$1 ORDER BY checkin_date DESC LIMIT 1`, uid))
	if errors.Is(err, sql.ErrNoRows) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	d, _ := time.Parse("2006-01-02", today)
	if last.Date == today {
		s.TodayRecord = last
		s.CanCheckin = false
		s.StreakDays = last.StreakDays
	} else if last.Date == d.AddDate(0, 0, -1).Format("2006-01-02") {
		s.StreakDays = last.StreakDays
	}
	return s, nil
}
func (r *checkinRepository) Calendar(ctx context.Context, uid int64, start, end string) ([]service.CheckinRecord, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+checkinColumns+` FROM user_checkins WHERE user_id=$1 AND checkin_date BETWEEN $2::date AND $3::date ORDER BY checkin_date`, uid, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]service.CheckinRecord, 0)
	for rows.Next() {
		v, err := scanCheckin(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}
func (r *checkinRepository) Claim(ctx context.Context, uid int64, date, mode string, req service.CheckinRequest, draw func(float64, float64) (float64, error)) (*service.CheckinRecord, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var balance float64
	// Serialize both modes and all tabs for this user, and lock against concurrent spending.
	err = tx.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active' FOR UPDATE`, uid).Scan(&balance)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	var exists bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM user_checkins WHERE user_id=$1 AND checkin_date=$2::date)`, uid, date).Scan(&exists); err != nil {
		return nil, err
	}
	if exists {
		return nil, service.ErrCheckinDuplicate
	}
	var c service.CheckinConfig
	err = tx.QueryRowContext(ctx, `SELECT enabled,luck_enabled,min_reward,max_reward,min_multiplier,max_multiplier FROM checkin_settings WHERE id=1 FOR SHARE`).Scan(&c.Enabled, &c.LuckEnabled, &c.MinReward, &c.MaxReward, &c.MinMultiplier, &c.MaxMultiplier)
	if err != nil {
		return nil, err
	}
	if err = c.Validate(); err != nil {
		return nil, err
	}
	if (mode == "normal" && !c.Enabled) || (mode == "luck" && !c.LuckEnabled) {
		return nil, service.ErrCheckinDisabled
	}
	reward, bet, mult := 0.0, 0.0, 1.0
	switch mode {
	case "normal":
		reward, err = draw(c.MinReward, c.MaxReward)
	case "luck":
		bet = req.BetAmount
		if req.UseMaxBalance {
			bet = math.Floor(balance*100) / 100
		}
		if math.IsNaN(bet) || math.IsInf(bet, 0) || bet < 0.01 || bet > balance || math.Abs(bet*100-math.Round(bet*100)) > 0.000001 {
			return nil, service.ErrCheckinBet
		}
		mult, err = draw(c.MinMultiplier, c.MaxMultiplier)
		reward = math.Round(bet*(mult-1)*1e8) / 1e8
	default:
		return nil, fmt.Errorf("unknown check-in mode")
	}
	if err != nil {
		return nil, err
	}
	var streak int
	err = tx.QueryRowContext(ctx, `SELECT COALESCE((SELECT streak_days FROM user_checkins WHERE user_id=$1 AND checkin_date=$2::date-1),0)+1`, uid, date).Scan(&streak)
	if err != nil {
		return nil, err
	}
	var newBalance float64
	err = tx.QueryRowContext(ctx, `UPDATE users SET balance=balance+$1,updated_at=NOW() WHERE id=$2 AND balance+$1>=0 RETURNING balance`, fmt.Sprintf("%.8f", reward), uid).Scan(&newBalance)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrCheckinBet
	}
	if err != nil {
		return nil, err
	}
	record, err := scanCheckin(tx.QueryRowContext(ctx, `INSERT INTO user_checkins(user_id,checkin_date,checkin_type,reward_amount,bet_amount,multiplier,balance_after,streak_days) VALUES($1,$2::date,$3,$4,$5,$6,$7,$8) RETURNING `+checkinColumns, uid, date, mode, fmt.Sprintf("%.8f", reward), fmt.Sprintf("%.8f", bet), mult, fmt.Sprintf("%.8f", newBalance), streak))
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return record, nil
}
