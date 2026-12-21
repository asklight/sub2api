package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// The roster includes people who registered on the selected Shanghai day, even
// if they have never claimed anything. Do not expose soft-deleted profiles.
const checkinRoster = `
    FROM users u
    LEFT JOIN user_checkins c ON c.user_id=u.id AND c.checkin_date=$1::date
    WHERE u.deleted_at IS NULL AND u.created_at < (($1::date+1)::timestamp AT TIME ZONE 'Asia/Shanghai')`

const checkinMatch = `
    ($2='all' OR ($2='checked' AND c.id IS NOT NULL)
        OR ($2='unchecked' AND c.id IS NULL) OR c.checkin_type=$2)
    AND ($3='' OR u.id::text=$3 OR strpos(lower(u.email),lower($3))>0
        OR strpos(lower(u.username),lower($3))>0)`

func (r *checkinRepository) AdminOverview(ctx context.Context, q service.CheckinAdminQuery) (*service.CheckinOverview, error) {
	// Keep the headline numbers and the paginated list on the same snapshot
	// while users check in. Only the filtered count depends on the search.
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	out := &service.CheckinOverview{Items: make([]service.CheckinAdminUser, 0)}
	s := &out.Summary
	err = tx.QueryRowContext(ctx, `
        SELECT count(*),
            count(*) FILTER (WHERE c.checkin_type='normal'),
            count(*) FILTER (WHERE c.checkin_type='luck'),
            COALESCE(sum(c.reward_amount) FILTER (WHERE c.checkin_type='normal'),0),
            COALESCE(sum(c.reward_amount) FILTER (WHERE c.checkin_type='luck'),0),
            COALESCE(sum(c.reward_amount),0), count(*) FILTER (WHERE `+checkinMatch+`)`+checkinRoster,
		q.Date, q.Filter, q.Search).Scan(&s.Users, &s.Normal, &s.Luck, &s.NormalAmount, &s.LuckAmount, &s.NetAmount, &out.Total)
	if err != nil {
		return nil, err
	}

	// Sum only the page's histories. reward_amount is already the net change
	// for luck check-ins, including losses and zero-value outcomes.
	rows, err := tx.QueryContext(ctx, `
        WITH page AS (
            SELECT u.id,COALESCE(u.username,'') AS username,COALESCE(u.email,'') AS email,u.role,
                c.checkin_type,c.reward_amount,c.bet_amount,c.multiplier,c.balance_after,c.streak_days,c.created_at
            `+checkinRoster+` AND `+checkinMatch+`
            ORDER BY c.created_at DESC NULLS LAST,u.id
            LIMIT $4 OFFSET $5
        )
        SELECT p.id,p.username,p.email,p.role,
            COALESCE(p.checkin_type,''),COALESCE(p.reward_amount,0),COALESCE(p.bet_amount,0),
            COALESCE(p.multiplier,0),COALESCE(p.balance_after,0),COALESCE(p.streak_days,0),p.created_at,
            COALESCE(h.last_date::text,''),h.total_days,h.total_amount,COALESCE(p.streak_days,h.yesterday,0)
        FROM page p
        CROSS JOIN LATERAL (
            SELECT max(checkin_date) AS last_date,count(*) AS total_days,COALESCE(sum(reward_amount),0) AS total_amount,
                max(streak_days) FILTER (WHERE checkin_date=$1::date-1) AS yesterday
            FROM user_checkins WHERE user_id=p.id AND checkin_date<=$1::date
        ) h
        ORDER BY p.created_at DESC NULLS LAST,p.id`, q.Date, q.Filter, q.Search, q.PageSize, (q.Page-1)*q.PageSize)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var user service.CheckinAdminUser
		var record service.CheckinRecord
		var created sql.NullTime
		if err := rows.Scan(&user.UserID, &user.Username, &user.Email, &user.Role,
			&record.CheckinType, &record.RewardAmount, &record.BetAmount, &record.Multiplier, &record.BalanceAfter, &record.StreakDays, &created,
			&user.LastDate, &user.TotalDays, &user.TotalAmount, &user.StreakDays); err != nil {
			return nil, err
		}
		if created.Valid {
			record.Date, record.CreatedAt = q.Date, created.Time
			user.Record = &record
		}
		out.Items = append(out.Items, user)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

func (r *checkinRepository) AdminHistory(ctx context.Context, uid int64, q service.CheckinAdminQuery) (*service.CheckinHistory, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	out := &service.CheckinHistory{Records: make([]service.CheckinRecord, 0)}
	err = tx.QueryRowContext(ctx, `
        SELECT (SELECT count(*) FROM user_checkins WHERE user_id=u.id AND checkin_date<=$2::date)
        FROM users u WHERE u.id=$1 AND u.deleted_at IS NULL
        AND u.created_at < (($2::date+1)::timestamp AT TIME ZONE 'Asia/Shanghai')`, uid, q.Date).Scan(&out.Total)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT `+checkinColumns+` FROM user_checkins
        WHERE user_id=$1 AND checkin_date<=$2::date
        ORDER BY checkin_date DESC LIMIT $3 OFFSET $4`, uid, q.Date, q.PageSize, (q.Page-1)*q.PageSize)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		record, err := scanCheckin(rows)
		if err != nil {
			return nil, err
		}
		out.Records = append(out.Records, *record)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return out, tx.Commit()
}
