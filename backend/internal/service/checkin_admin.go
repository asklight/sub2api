package service

import (
	"context"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var ErrCheckinQuery = infraerrors.BadRequest("CHECKIN_INVALID_QUERY", "Invalid check-in date, filter or pagination")

type CheckinAdminQuery struct {
	Date, Filter, Search string
	Page, PageSize       int
}

type CheckinSummary struct {
	Users        int64   `json:"users"`
	Normal       int64   `json:"normal"`
	Luck         int64   `json:"luck"`
	NormalAmount float64 `json:"normal_amount"`
	LuckAmount   float64 `json:"luck_amount"`
	NetAmount    float64 `json:"net_amount"`
}

type CheckinAdminUser struct {
	UserID      int64          `json:"user_id"`
	Username    string         `json:"username"`
	Email       string         `json:"email"`
	Role        string         `json:"role"`
	Record      *CheckinRecord `json:"record"`
	LastDate    string         `json:"last_date"`
	StreakDays  int            `json:"streak_days"`
	TotalDays   int64          `json:"total_days"`
	TotalAmount float64        `json:"total_amount"`
}

type CheckinOverview struct {
	Date    string             `json:"date"`
	Today   string             `json:"today"`
	Summary CheckinSummary     `json:"summary"`
	Total   int64              `json:"total"`
	Items   []CheckinAdminUser `json:"items"`
}

type CheckinHistory struct {
	Total   int64           `json:"total"`
	Records []CheckinRecord `json:"records"`
}

func (q *CheckinAdminQuery) normalize(today string) error {
	if q.Date == "" {
		q.Date = today
	}
	if date, err := time.Parse(time.DateOnly, q.Date); err != nil || date.Year() < 1 || q.Date > today {
		return ErrCheckinQuery
	}
	if q.Page < 1 || q.PageSize < 1 || q.PageSize > 100 || q.Page > math.MaxInt/q.PageSize {
		return ErrCheckinQuery
	}
	q.Search = strings.TrimSpace(q.Search)
	if !utf8.ValidString(q.Search) || utf8.RuneCountInString(q.Search) > 128 || strings.ContainsRune(q.Search, 0) {
		return ErrCheckinQuery
	}
	switch q.Filter {
	case "":
		q.Filter = "all"
	case "all", "checked", "unchecked", "normal", "luck":
	default:
		return ErrCheckinQuery
	}
	return nil
}

func (s *CheckinService) AdminOverview(ctx context.Context, q CheckinAdminQuery) (*CheckinOverview, error) {
	today := checkinDate(s.now())
	if err := q.normalize(today); err != nil {
		return nil, err
	}
	result, err := s.repo.AdminOverview(ctx, q)
	if err != nil {
		return nil, err
	}
	result.Date, result.Today = q.Date, today
	return result, nil
}

func (s *CheckinService) AdminHistory(ctx context.Context, uid int64, q CheckinAdminQuery) (*CheckinHistory, error) {
	if uid <= 0 || q.normalize(checkinDate(s.now())) != nil || q.Filter != "all" || q.Search != "" {
		return nil, ErrCheckinQuery
	}
	return s.repo.AdminHistory(ctx, uid, q)
}
