package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestCheckinAdminRosterAndHistory(t *testing.T) {
	db := checkinTestDB(t)
	_, err := db.Exec(`
        ALTER TABLE users ADD COLUMN username text, ADD COLUMN email text, ADD COLUMN role text DEFAULT 'user',
            ADD COLUMN created_at timestamptz DEFAULT '2026-01-01 00:00Z';
        UPDATE users SET username='Alice',email='abc@example.invalid' WHERE id=1;
        UPDATE users SET username='陈同学',email='luck_2@example.invalid' WHERE id=2;
        UPDATE users SET role='admin' WHERE id=3;
        UPDATE users SET created_at='2026-12-20 15:59:59Z' WHERE id=4;
        INSERT INTO users(id,balance,deleted_at) VALUES (5,1,now());
        INSERT INTO users(id,balance,created_at) VALUES (6,1,'2026-12-20 16:00Z');
        INSERT INTO user_checkins(user_id,checkin_date,checkin_type,reward_amount,bet_amount,multiplier,balance_after,streak_days,created_at)
        VALUES
            (1,'2026-12-19','normal',0.20,0,1,10,1,'2026-12-19 14:00Z'),
            (1,'2026-12-20','normal',0.15,0,1,10.15,2,'2026-12-20 12:00Z'),
            (1,'2026-12-21','normal',0.50,0,1,10.65,3,'2026-12-20 16:01Z'),
            (2,'2026-12-20','luck',-0.2501,1.79,0.86,4.7499,1,'2026-12-20 13:00Z'),
            (3,'2026-12-19','normal',0,0,1,5,1,'2026-12-19 13:00Z'),
            (5,'2026-12-20','normal',40,0,1,50,1,'2026-12-20 12:00Z');
    `)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	svc := service.NewCheckinService(NewCheckinRepository(db), nil, nil)
	q := service.CheckinAdminQuery{Date: "2026-12-20", Page: 1, PageSize: 20}
	repo := NewCheckinRepository(db)
	query := func(filter, search string, page, size int) *service.CheckinOverview {
		t.Helper()
		v, err := repo.AdminOverview(ctx, service.CheckinAdminQuery{Date: q.Date, Filter: filter, Search: search, Page: page, PageSize: size})
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	v := query("all", "", 1, 20)
	want := service.CheckinSummary{Users: 4, Normal: 1, Luck: 1, NormalAmount: 0.15, LuckAmount: -0.2501, NetAmount: -0.1001}
	if v.Summary != want || v.Total != 4 || len(v.Items) != 4 {
		t.Fatalf("overview: %+v", v)
	}
	luck, normal, missed, never := v.Items[0], v.Items[1], v.Items[2], v.Items[3]
	if luck.UserID != 2 || luck.Record == nil || luck.Record.RewardAmount != -0.2501 || luck.Record.BetAmount != 1.79 || luck.Record.Multiplier != 0.86 {
		t.Fatalf("luck: %+v", luck)
	}
	if normal.UserID != 1 || normal.StreakDays != 2 || normal.LastDate != q.Date || normal.TotalDays != 2 || normal.TotalAmount != 0.35 {
		t.Fatalf("later check-in leaked: %+v", normal)
	}
	if missed.Record != nil || missed.Role != "admin" || missed.StreakDays != 1 || missed.LastDate != "2026-12-19" || never.Record != nil || never.TotalDays != 0 || never.LastDate != "" {
		t.Fatalf("unchecked: %+v %+v", missed, never)
	}
	for _, tc := range []struct {
		f, s      string
		total, id int64
	}{
		{"checked", "", 2, 2}, {"unchecked", "", 2, 3}, {"normal", "", 1, 1}, {"luck", "", 1, 2}, {"all", "ALIce", 1, 1}, {"all", "陈同", 1, 2},
		{"all", "abc@", 1, 1}, {"all", "4", 1, 4}, {"all", "_", 1, 2}, {"all", "%", 0, 0}, {"unchecked", "abc", 0, 0},
	} {
		res := query(tc.f, tc.s, 1, 1)
		if res.Summary != want || res.Total != tc.total || (tc.total > 0 && (len(res.Items) != 1 || res.Items[0].UserID != tc.id)) || (tc.total == 0 && len(res.Items) != 0) {
			t.Fatalf("%+v: %+v", tc, res)
		}
	}
	if res := query("checked", "", 2, 1); res.Total != 2 || len(res.Items) != 1 || res.Items[0].UserID != 1 {
		t.Fatal(res)
	}
	if res := query("checked", "", 3, 1); res.Total != 2 || len(res.Items) != 0 || res.Items == nil {
		t.Fatal(res)
	}
	q.PageSize = 1
	for page, date := range []string{"2026-12-20", "2026-12-19"} {
		q.Page = page + 1
		h, err := repo.AdminHistory(ctx, 1, q)
		if err != nil || h.Total != 2 || len(h.Records) != 1 || h.Records[0].Date != date {
			t.Fatalf("history: %+v %v", h, err)
		}
	}
	if h, err := repo.AdminHistory(ctx, 4, q); err != nil || h.Total != 0 || h.Records == nil {
		t.Fatalf("empty history: %+v %v", h, err)
	}
	for _, id := range []int64{5, 6, 999} {
		if _, err := repo.AdminHistory(ctx, id, q); err != service.ErrUserNotFound {
			t.Fatalf("unavailable user %d: %v", id, err)
		}
	}
	q.Date = "2026-12-19"
	if res := query("checked", "", 1, 20); res.Total != 2 || res.Items[1].Record == nil || res.Items[1].Record.RewardAmount != 0 {
		t.Fatalf("zero reward: %+v", res)
	}
	q.Date = "2026-12-21"
	if res := query("unchecked", "", 1, 20); res.Total != 4 || res.Items[1].StreakDays != 0 {
		t.Fatalf("streak reset: %+v", res)
	}
	// The default day comes from the service clock, not PostgreSQL session time.
	current, err := svc.AdminOverview(ctx, service.CheckinAdminQuery{Page: 1, PageSize: 10})
	if err != nil || current.Date != current.Today || current.Date == "" {
		t.Fatalf("server date: %+v %v", current, err)
	}
	if _, err := time.Parse(time.DateOnly, current.Today); err != nil {
		t.Fatal(err)
	}
}
