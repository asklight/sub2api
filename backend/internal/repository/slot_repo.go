package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
)

type slotRepository struct{ db *sql.DB }

func NewSlotRepository(db *sql.DB) service.SlotRepository { return &slotRepository{db: db} }

const slotColumns = `id,request_id::text,play_date::text,tier,outcome,cost,principal,reward,streak_bonus,bomb,streak,status,awarded,balance_after,created_at,expires_at,settled_at`

func scanSlot(s checkinScanner) (*service.SlotRound, error) {
	v := new(service.SlotRound)
	e := s.Scan(&v.ID, &v.RequestID, &v.Date, &v.Tier, &v.Outcome, &v.Cost, &v.Principal, &v.Reward, &v.StreakBonus, &v.Bomb, &v.Streak, &v.Status, &v.Awarded, &v.BalanceAfter, &v.CreatedAt, &v.ExpiresAt, &v.SettledAt)
	return v, e
}
func slotMoney(v float64) string { return fmt.Sprintf("%.8f", v) }
func slotDay(t time.Time) string {
	return t.In(time.FixedZone("Asia/Shanghai", 8*3600)).Format("2006-01-02")
}
func (r *slotRepository) Config(ctx context.Context) (service.SlotConfig, error) {
	var data []byte
	e := r.db.QueryRowContext(ctx, `SELECT config FROM slot_settings WHERE id=1`).Scan(&data)
	if errors.Is(e, sql.ErrNoRows) {
		data, e = json.Marshal(service.DefaultSlotConfig())
		if e != nil {
			return service.SlotConfig{}, e
		}
		if _, e = r.db.ExecContext(ctx, `INSERT INTO slot_settings(id,config) VALUES(1,$1::jsonb) ON CONFLICT DO NOTHING`, string(data)); e != nil {
			return service.SlotConfig{}, e
		}
		e = r.db.QueryRowContext(ctx, `SELECT config FROM slot_settings WHERE id=1`).Scan(&data)
	}
	c := service.SlotConfig{}
	if e != nil {
		return c, e
	}
	if e = json.Unmarshal(data, &c); e != nil {
		return c, e
	}
	return c, c.Validate()
}
func (r *slotRepository) SaveConfig(ctx context.Context, c service.SlotConfig) error {
	if e := c.Validate(); e != nil {
		return e
	}
	data, e := json.Marshal(c)
	if e != nil {
		return e
	}
	_, e = r.db.ExecContext(ctx, `INSERT INTO slot_settings(id,config) VALUES(1,$1::jsonb) ON CONFLICT(id) DO UPDATE SET config=EXCLUDED.config,updated_at=NOW()`, string(data))
	return e
}
func (r *slotRepository) lockUser(ctx context.Context, uid int64) (*sql.Tx, float64, error) {
	tx, e := r.db.BeginTx(ctx, nil)
	if e != nil {
		return nil, 0, e
	}
	var balance float64
	e = tx.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1 AND deleted_at IS NULL AND status='active' FOR UPDATE`, uid).Scan(&balance)
	if e != nil {
		_ = tx.Rollback()
		if errors.Is(e, sql.ErrNoRows) {
			e = service.ErrUserNotFound
		}
		return nil, 0, e
	}
	return tx, balance, nil
}
func slotBalance(ctx context.Context, tx *sql.Tx, uid int64, delta float64) (float64, error) {
	var balance float64
	e := tx.QueryRowContext(ctx, `UPDATE users SET balance=balance+$2,updated_at=NOW() WHERE id=$1 AND balance+$2>=0 RETURNING balance`, uid, slotMoney(delta)).Scan(&balance)
	if errors.Is(e, sql.ErrNoRows) {
		e = service.ErrSlotBalance
	}
	return balance, e
}
func settleSlot(ctx context.Context, tx *sql.Tx, uid int64, v *service.SlotRound, action string, now time.Time, draw func(int) (int, error)) error {
	if v.Status != "pending" {
		return nil
	}
	v.Awarded = v.Reward + v.StreakBonus
	v.Status = "collected"
	if !now.Before(v.ExpiresAt) {
		v.Status = "expired"
	} else if action == "double" {
		coin, e := draw(2)
		if e != nil {
			return e
		}
		if coin == 0 {
			v.Awarded *= 2
			v.Status = "doubled"
		} else {
			v.Awarded = 0
			v.Status = "double_lost"
		}
	}
	balance, e := slotBalance(ctx, tx, uid, v.Awarded)
	if e != nil {
		return e
	}
	v.BalanceAfter = balance
	v.SettledAt = &now
	_, e = tx.ExecContext(ctx, `UPDATE user_slot_rounds SET status=$2,awarded=$3,balance_after=$4,settled_at=$5 WHERE id=$1`, v.ID, v.Status, slotMoney(v.Awarded), slotMoney(balance), now)
	return e
}
func expireSlot(ctx context.Context, tx *sql.Tx, uid int64, now time.Time) error {
	v, e := scanSlot(tx.QueryRowContext(ctx, `SELECT `+slotColumns+` FROM user_slot_rounds WHERE user_id=$1 AND status='pending' AND expires_at<=$2`, uid, now))
	if errors.Is(e, sql.ErrNoRows) {
		return nil
	}
	if e != nil {
		return e
	}
	return settleSlot(ctx, tx, uid, v, "collect", now, nil)
}
func (r *slotRepository) Spin(ctx context.Context, uid int64, req service.SlotSpinRequest, now time.Time, draw func(int) (int, error)) (*service.SlotRound, error) {
	id, e := uuid.Parse(req.RequestID)
	if e != nil || id == uuid.Nil {
		return nil, service.ErrSlotRequest
	}
	tier, key := req.Tier, id.String()
	if _, e = r.Config(ctx); e != nil {
		return nil, e
	}
	tx, balance, e := r.lockUser(ctx, uid)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	// A retried POST returns the original round, including its settled result.
	v, e := scanSlot(tx.QueryRowContext(ctx, `SELECT `+slotColumns+` FROM user_slot_rounds WHERE user_id=$1 AND request_id=$2::uuid`, uid, key))
	if e == nil {
		if v.Tier != tier {
			return nil, service.ErrSlotRequest
		}
		if v.Status == "pending" && !now.Before(v.ExpiresAt) {
			if e = settleSlot(ctx, tx, uid, v, "collect", now, nil); e != nil {
				return nil, e
			}
		}
		return v, tx.Commit()
	}
	if !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	if e = expireSlot(ctx, tx, uid, now); e != nil {
		return nil, e
	}
	if e = tx.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, uid).Scan(&balance); e != nil {
		return nil, e
	}
	var pending bool
	if e = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM user_slot_rounds WHERE user_id=$1 AND status='pending')`, uid).Scan(&pending); e != nil {
		return nil, e
	}
	if pending {
		return nil, service.ErrSlotPending
	}
	var data []byte
	var c service.SlotConfig
	if e = tx.QueryRowContext(ctx, `SELECT config FROM slot_settings WHERE id=1 FOR SHARE`).Scan(&data); e != nil {
		return nil, e
	}
	if e = json.Unmarshal(data, &c); e != nil {
		return nil, e
	}
	if e = c.Validate(); e != nil {
		return nil, e
	}
	if !c.Enabled {
		return nil, service.ErrSlotDisabled
	}
	var selected *service.SlotTier
	for i := range c.Tiers {
		if c.Tiers[i].ID == tier {
			selected = &c.Tiers[i]
		}
	}
	if selected == nil {
		return nil, service.ErrSlotRequest
	}
	effective, e := c.SpinTierForBalance(*selected, balance, req)
	if e != nil {
		return nil, e
	}
	t := effective.Tier
	day := slotDay(now)
	_, e = tx.ExecContext(ctx, `INSERT INTO user_slot_state(user_id,tier,play_date) VALUES($1,$2,$3::date) ON CONFLICT(user_id,tier) DO UPDATE SET plays=CASE WHEN user_slot_state.play_date=EXCLUDED.play_date THEN user_slot_state.plays ELSE 0 END,bomb_used=CASE WHEN user_slot_state.play_date=EXCLUDED.play_date THEN user_slot_state.bomb_used ELSE 0 END,play_date=EXCLUDED.play_date`, uid, tier, day)
	if e != nil {
		return nil, e
	}
	var plays, streak int
	if e = tx.QueryRowContext(ctx, `SELECT plays,streak FROM user_slot_state WHERE user_id=$1 AND tier=$2`, uid, tier).Scan(&plays, &streak); e != nil {
		return nil, e
	}
	if plays >= t.DailyLimit {
		return nil, service.ErrSlotLimit
	}
	if balance < t.Cost {
		return nil, service.ErrSlotBalance
	}
	roll, e := draw(10000)
	if e != nil {
		return nil, e
	}
	result := service.SlotResult(t, roll, plays, streak, balance)
	v = &result
	v.RequestID = key
	v.Date = day
	v.CreatedAt = now
	v.ExpiresAt = now.Add(60 * time.Second)
	if v.Status != "pending" {
		v.SettledAt = &now
	}
	v.BalanceAfter, e = slotBalance(ctx, tx, uid, -v.Cost+v.Principal-v.Bomb)
	if e != nil {
		return nil, e
	}
	_, e = tx.ExecContext(ctx, `UPDATE user_slot_state SET plays=plays+1,streak=$3,bomb_used=bomb_used+$4 WHERE user_id=$1 AND tier=$2`, uid, tier, v.Streak, slotMoney(v.Bomb))
	if e != nil {
		return nil, e
	}
	e = tx.QueryRowContext(ctx, `INSERT INTO user_slot_rounds(user_id,request_id,play_date,tier,outcome,cost,principal,reward,streak_bonus,bomb,streak,status,balance_after,created_at,expires_at,settled_at) VALUES($1,$2::uuid,$3::date,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16) RETURNING id`, uid, key, day, tier, v.Outcome, slotMoney(v.Cost), slotMoney(v.Principal), slotMoney(v.Reward), slotMoney(v.StreakBonus), slotMoney(v.Bomb), v.Streak, v.Status, slotMoney(v.BalanceAfter), now, v.ExpiresAt, v.SettledAt).Scan(&v.ID)
	if e != nil {
		return nil, e
	}
	return v, tx.Commit()
}
func (r *slotRepository) Settle(ctx context.Context, uid, id int64, action string, now time.Time, draw func(int) (int, error)) (*service.SlotRound, error) {
	if action != "collect" && action != "double" {
		return nil, service.ErrSlotRequest
	}
	tx, _, e := r.lockUser(ctx, uid)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	v, e := scanSlot(tx.QueryRowContext(ctx, `SELECT `+slotColumns+` FROM user_slot_rounds WHERE user_id=$1 AND id=$2`, uid, id))
	if errors.Is(e, sql.ErrNoRows) {
		return nil, service.ErrSlotNotFound
	}
	if e != nil {
		return nil, e
	}
	if e = settleSlot(ctx, tx, uid, v, action, now, draw); e != nil {
		return nil, e
	}
	return v, tx.Commit()
}
func (r *slotRepository) Status(ctx context.Context, uid int64, now time.Time) (*service.SlotStatus, error) {
	c, e := r.Config(ctx)
	if e != nil {
		return nil, e
	}
	tx, _, e := r.lockUser(ctx, uid)
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	if e = expireSlot(ctx, tx, uid, now); e != nil {
		return nil, e
	}
	s := &service.SlotStatus{Enabled: c.Enabled, Today: slotDay(now), Timezone: "Asia/Shanghai", ServerTime: now, Tiers: make([]service.SlotTierStatus, 0, 3), Records: make([]service.SlotRound, 0)}
	if e = tx.QueryRowContext(ctx, `SELECT balance FROM users WHERE id=$1`, uid).Scan(&s.Balance); e != nil {
		return nil, e
	}
	for _, t := range c.Tiers {
		effective := c.ResolveSlotTier(t, s.Balance)
		outcomes := make([]service.SlotPlayerOutcome, len(effective.Tier.Outcomes))
		for i, o := range effective.Tier.Outcomes {
			outcomes[i] = service.SlotPlayerOutcome{
				ID:     o.ID,
				Kind:   o.Kind,
				Reward: o.Reward,
			}
		}
		v := service.SlotTierStatus{
			ID:            effective.Tier.ID,
			Cost:          effective.Tier.Cost,
			DailyLimit:    effective.Tier.DailyLimit,
			BombRate:      effective.Tier.BombRate,
			FirstReward:   effective.Tier.FirstReward,
			StreakBonuses: effective.Tier.StreakBonuses,
			Outcomes:      outcomes,
			Remaining:     t.DailyLimit,
		}
		var date string
		var plays int
		e = tx.QueryRowContext(ctx, `SELECT play_date::text,plays,streak,bomb_used FROM user_slot_state WHERE user_id=$1 AND tier=$2`, uid, t.ID).Scan(&date, &plays, &v.Streak, &v.BombUsed)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return nil, e
		}
		if date == s.Today {
			v.Remaining = int(math.Max(0, float64(t.DailyLimit-plays)))
		} else {
			v.BombUsed = 0
		}
		v.MaxBomb = service.SlotMaxBomb(effective.Tier, s.Balance)
		s.Tiers = append(s.Tiers, v)
	}
	if e = tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(-cost+principal-bomb+awarded),0) FROM user_slot_rounds WHERE user_id=$1 AND play_date=$2::date`, uid, s.Today).Scan(&s.TodayNet); e != nil {
		return nil, e
	}
	s.Pending, e = scanSlot(tx.QueryRowContext(ctx, `SELECT `+slotColumns+` FROM user_slot_rounds WHERE user_id=$1 AND status='pending'`, uid))
	if errors.Is(e, sql.ErrNoRows) {
		s.Pending = nil
	} else if e != nil {
		return nil, e
	}
	rows, e := tx.QueryContext(ctx, `SELECT `+slotColumns+` FROM user_slot_rounds WHERE user_id=$1 ORDER BY id DESC LIMIT 50`, uid)
	if e != nil {
		return nil, e
	}
	for rows.Next() {
		v, e := scanSlot(rows)
		if e != nil {
			rows.Close()
			return nil, e
		}
		s.Records = append(s.Records, *v)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	return s, tx.Commit()
}
func (r *slotRepository) ExpiredUsers(ctx context.Context, now time.Time) ([]int64, error) {
	rows, e := r.db.QueryContext(ctx, `SELECT user_id FROM user_slot_rounds WHERE status='pending' AND expires_at<=$1 ORDER BY expires_at LIMIT 100`, now)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var uid int64
		if e = rows.Scan(&uid); e != nil {
			return nil, e
		}
		out = append(out, uid)
	}
	return out, rows.Err()
}
func slotStatsRangeDates(day, rng string) (sql.NullString, string, error) {
	normalized, err := service.NormalizeSlotStatsRange(rng)
	if err != nil {
		return sql.NullString{}, "", err
	}
	if normalized == "all" {
		return sql.NullString{}, day, nil
	}
	parsed, err := time.Parse("2006-01-02", day)
	if err != nil {
		return sql.NullString{}, "", service.ErrSlotRequest
	}
	switch normalized {
	case "7d":
		return sql.NullString{String: parsed.AddDate(0, 0, -6).Format("2006-01-02"), Valid: true}, day, nil
	case "30d":
		return sql.NullString{String: parsed.AddDate(0, 0, -29).Format("2006-01-02"), Valid: true}, day, nil
	default:
		return sql.NullString{String: day, Valid: true}, day, nil
	}
}

func (r *slotRepository) queryUserLeaderboard(ctx context.Context, start sql.NullString, end, orderClause string, limit int) ([]service.SlotUserStats, error) {
	q := fmt.Sprintf(`SELECT r.user_id,COALESCE(u.username,''),COALESCE(u.email,''),COUNT(*),COALESCE(SUM(r.cost),0),COALESCE(SUM(r.cost-r.principal),0),COALESCE(SUM(r.bomb),0),COALESCE(SUM(r.awarded),0),COALESCE(SUM(CASE WHEN r.status='doubled' THEN r.streak_bonus*2 WHEN r.status IN ('collected','expired') THEN r.streak_bonus ELSE 0 END),0),COALESCE(SUM(-r.cost+r.principal-r.bomb+r.awarded),0) AS user_net FROM user_slot_rounds r LEFT JOIN users u ON u.id=r.user_id WHERE ($1::date IS NULL OR r.play_date>=$1::date) AND r.play_date<=$2::date GROUP BY r.user_id,u.username,u.email ORDER BY %s LIMIT $3`, orderClause)
	rows, e := r.db.QueryContext(ctx, q, start, end, limit)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := make([]service.SlotUserStats, 0)
	for rows.Next() {
		var item service.SlotUserStats
		if e = rows.Scan(&item.UserID, &item.Username, &item.Email, &item.Rounds, &item.PaidCost, &item.StakeKept, &item.BombDeducted, &item.Awarded, &item.StreakAwarded, &item.UserNet); e != nil {
			return nil, e
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *slotRepository) Stats(ctx context.Context, day, rng string) (*service.SlotStats, error) {
	normalized, e := service.NormalizeSlotStatsRange(rng)
	if e != nil {
		return nil, e
	}
	startNull, endDate, e := slotStatsRangeDates(day, normalized)
	if e != nil {
		return nil, e
	}
	s := &service.SlotStats{
		Today:     day,
		Range:     normalized,
		StartDate: startNull.String,
		EndDate:   endDate,
		Daily:     make([]service.SlotDailyStats, 0),
	}
	var minDate string
	e = r.db.QueryRowContext(ctx, `SELECT COUNT(*),COUNT(DISTINCT user_id),COALESCE(SUM(awarded) FILTER(WHERE tier='free'),0),COALESCE(SUM(cost),0),COALESCE(SUM(principal),0),COALESCE(SUM(cost-principal),0),COALESCE(SUM(awarded) FILTER(WHERE tier<>'free'),0),COALESCE(SUM(bomb),0),COALESCE(SUM(CASE WHEN status='doubled' THEN streak_bonus*2 WHEN status IN ('collected','expired') THEN streak_bonus ELSE 0 END),0),COALESCE(SUM(reward+streak_bonus) FILTER(WHERE status='pending'),0),COALESCE(SUM(cost-principal+bomb-awarded),0),COALESCE(SUM(bomb-awarded) FILTER(WHERE tier='free'),0),COALESCE(SUM(cost-principal+bomb-awarded) FILTER(WHERE tier<>'free'),0),COUNT(*) FILTER(WHERE status='doubled'),COUNT(*) FILTER(WHERE status='double_lost'),COALESCE(SUM(CASE WHEN status='double_lost' THEN reward+streak_bonus WHEN status='doubled' THEN -(reward+streak_bonus) ELSE 0 END),0),COALESCE(MIN(play_date)::text,'') FROM user_slot_rounds WHERE ($1::date IS NULL OR play_date>=$1::date) AND play_date<=$2::date`, startNull, endDate).Scan(&s.Rounds, &s.Players, &s.FreeAwarded, &s.PaidCost, &s.PrincipalReturned, &s.StakeKept, &s.PaidAwarded, &s.BombDeducted, &s.StreakAwarded, &s.PendingRewards, &s.PlatformNet, &s.FreeNet, &s.PaidNet, &s.DoubleWins, &s.DoubleLosses, &s.DoublePlatformNet, &minDate)
	if e != nil {
		return nil, e
	}
	if normalized == "all" {
		s.StartDate = minDate
	}

	tierOrder := []string{"free", "normal", "premium"}
	tierMap := make(map[string]service.SlotTierStats, len(tierOrder))
	for _, tier := range tierOrder {
		tierMap[tier] = service.SlotTierStats{Tier: tier}
	}
	tierRows, e := r.db.QueryContext(ctx, `SELECT tier,COUNT(*),COUNT(DISTINCT user_id),COALESCE(SUM(cost),0),COALESCE(SUM(principal),0),COALESCE(SUM(cost-principal),0),COALESCE(SUM(bomb),0),COALESCE(SUM(awarded),0),COALESCE(SUM(CASE WHEN status='doubled' THEN streak_bonus*2 WHEN status IN ('collected','expired') THEN streak_bonus ELSE 0 END),0),COALESCE(SUM(reward+streak_bonus) FILTER(WHERE status='pending'),0),COALESCE(SUM(cost-principal+bomb-awarded),0) FROM user_slot_rounds WHERE ($1::date IS NULL OR play_date>=$1::date) AND play_date<=$2::date GROUP BY tier`, startNull, endDate)
	if e != nil {
		return nil, e
	}
	for tierRows.Next() {
		var item service.SlotTierStats
		if e = tierRows.Scan(&item.Tier, &item.Rounds, &item.Players, &item.Cost, &item.PrincipalReturned, &item.StakeKept, &item.BombDeducted, &item.Awarded, &item.StreakAwarded, &item.PendingRewards, &item.PlatformNet); e != nil {
			tierRows.Close()
			return nil, e
		}
		tierMap[item.Tier] = item
	}
	if e = tierRows.Err(); e != nil {
		tierRows.Close()
		return nil, e
	}
	tierRows.Close()
	s.ByTier = make([]service.SlotTierStats, 0, len(tierOrder))
	for _, tier := range tierOrder {
		s.ByTier = append(s.ByTier, tierMap[tier])
	}

	dailyRows, e := r.db.QueryContext(ctx, `SELECT play_date::text,COUNT(*),COUNT(DISTINCT user_id),COALESCE(SUM(cost),0),COALESCE(SUM(principal),0),COALESCE(SUM(cost-principal),0),COALESCE(SUM(bomb),0),COALESCE(SUM(awarded) FILTER(WHERE tier='free'),0),COALESCE(SUM(awarded) FILTER(WHERE tier<>'free'),0),COALESCE(SUM(reward+streak_bonus) FILTER(WHERE status='pending'),0),COALESCE(SUM(cost-principal+bomb-awarded),0) FROM user_slot_rounds WHERE ($1::date IS NULL OR play_date>=$1::date) AND play_date<=$2::date GROUP BY play_date ORDER BY play_date DESC LIMIT 60`, startNull, endDate)
	if e != nil {
		return nil, e
	}
	for dailyRows.Next() {
		var item service.SlotDailyStats
		if e = dailyRows.Scan(&item.Date, &item.Rounds, &item.Players, &item.PaidCost, &item.PrincipalReturned, &item.StakeKept, &item.BombDeducted, &item.FreeAwarded, &item.PaidAwarded, &item.PendingRewards, &item.PlatformNet); e != nil {
			dailyRows.Close()
			return nil, e
		}
		s.Daily = append(s.Daily, item)
	}
	if e = dailyRows.Err(); e != nil {
		dailyRows.Close()
		return nil, e
	}
	dailyRows.Close()

	s.TopWinners, e = r.queryUserLeaderboard(ctx, startNull, endDate, "user_net DESC, COUNT(*) DESC, r.user_id ASC", 20)
	if e != nil {
		return nil, e
	}
	s.TopContributors, e = r.queryUserLeaderboard(ctx, startNull, endDate, "user_net ASC, COALESCE(SUM(r.bomb),0) DESC, r.user_id ASC", 20)
	if e != nil {
		return nil, e
	}
	return s, nil
}
