package handler

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newReliefTestContext(method, target, body string, userID int64) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(method, target, strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	if userID > 0 {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: userID})
	}
	return c, recorder
}

func TestReliefUserEndpointsRequireAuthentication(t *testing.T) {
	h := NewReliefHandler(nil)
	tests := []struct {
		name   string
		method string
		target string
		body   string
		call   func(*gin.Context)
	}{
		{"status", http.MethodGet, "/api/v1/relief/status", "", h.Status},
		{
			"borrow",
			http.MethodPost,
			"/api/v1/relief/borrow",
			`{"request_id":"f47ac10b-58cc-4372-a567-0e02b2c3d479","terms_key":"v1","accepted":true}`,
			h.Borrow,
		},
		{
			"repay",
			http.MethodPost,
			"/api/v1/relief/repay",
			`{"request_id":"f47ac10b-58cc-4372-a567-0e02b2c3d479","loan_id":1,"amount_cents":100}`,
			h.Repay,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, recorder := newReliefTestContext(tt.method, tt.target, tt.body, 0)
			tt.call(c)
			require.Equal(t, http.StatusUnauthorized, recorder.Code)
		})
	}
}

func TestReliefBorrowRequestStrictParsing(t *testing.T) {
	valid := `{"request_id":"f47ac10b-58cc-4372-a567-0e02b2c3d479","terms_key":"v1","accepted":true}`

	tests := []struct {
		name    string
		body    string
		want    service.ReliefBorrowRequest
		wantErr bool
	}{
		{
			name: "valid",
			body: valid,
			want: service.ReliefBorrowRequest{
				RequestID: "f47ac10b-58cc-4372-a567-0e02b2c3d479",
				TermsKey:  "v1",
				Accepted:  true,
			},
		},
		{
			name: "accepted false remains false",
			body: `{"request_id":"f47ac10b-58cc-4372-a567-0e02b2c3d479","terms_key":"v1","accepted":false}`,
			want: service.ReliefBorrowRequest{
				RequestID: "f47ac10b-58cc-4372-a567-0e02b2c3d479",
				TermsKey:  "v1",
			},
		},
		{name: "missing field", body: `{"request_id":"id","terms_key":"v1"}`, wantErr: true},
		{name: "extra field", body: `{"request_id":"id","terms_key":"v1","accepted":true,"user_id":7}`, wantErr: true},
		{name: "duplicate field", body: `{"request_id":"id","request_id":"id2","terms_key":"v1","accepted":true}`, wantErr: true},
		{name: "null field", body: `{"request_id":"id","terms_key":"v1","accepted":null}`, wantErr: true},
		{name: "wrong type", body: `{"request_id":"id","terms_key":"v1","accepted":"true"}`, wantErr: true},
		{name: "trailing json", body: valid + ` {}`, wantErr: true},
		{name: "array", body: `[]`, wantErr: true},
		{name: "oversized", body: valid + strings.Repeat(" ", int(maxReliefJSONBodyBytes)), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := newReliefTestContext(http.MethodPost, "/api/v1/relief/borrow", tt.body, 7)
			got, err := decodeReliefBorrowRequest(c)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestReliefRepayRequestStrictParsing(t *testing.T) {
	valid := `{"request_id":"f47ac10b-58cc-4372-a567-0e02b2c3d479","loan_id":12,"amount_cents":3400}`

	tests := []struct {
		name    string
		body    string
		want    service.ReliefRepayRequest
		wantErr bool
	}{
		{
			name: "valid integers",
			body: valid,
			want: service.ReliefRepayRequest{
				RequestID:   "f47ac10b-58cc-4372-a567-0e02b2c3d479",
				LoanID:      12,
				AmountCents: 3400,
			},
		},
		{
			name: "zero values parse for service validation",
			body: `{"request_id":"id","loan_id":0,"amount_cents":0}`,
			want: service.ReliefRepayRequest{RequestID: "id"},
		},
		{name: "decimal rejected", body: `{"request_id":"id","loan_id":1.5,"amount_cents":100}`, wantErr: true},
		{name: "string rejected", body: `{"request_id":"id","loan_id":"1","amount_cents":100}`, wantErr: true},
		{name: "null rejected", body: `{"request_id":"id","loan_id":null,"amount_cents":100}`, wantErr: true},
		{name: "extra user id rejected", body: `{"request_id":"id","loan_id":1,"amount_cents":100,"user_id":9}`, wantErr: true},
		{name: "missing field", body: `{"request_id":"id","loan_id":1}`, wantErr: true},
		{name: "trailing value", body: valid + " null", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := newReliefTestContext(http.MethodPost, "/api/v1/relief/repay", tt.body, 7)
			got, err := decodeReliefRepayRequest(c)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestReliefConfigRequiresAllNineFields(t *testing.T) {
	fields := []string{
		"enabled",
		"threshold_cents",
		"principal_cents",
		"interest_bps",
		"term_days",
		"cooldown_days",
		"min_account_days",
		"daily_cap_cents",
		"reserve_cents",
	}
	validFields := map[string]any{
		"enabled":          false,
		"threshold_cents":  int64(0),
		"principal_cents":  int64(0),
		"interest_bps":     int64(0),
		"term_days":        int64(0),
		"cooldown_days":    int64(0),
		"min_account_days": int64(0),
		"daily_cap_cents":  int64(0),
		"reserve_cents":    int64(0),
	}
	validBytes, err := json.Marshal(validFields)
	require.NoError(t, err)

	c, _ := newReliefTestContext(http.MethodPut, "/api/v1/admin/relief/settings", string(validBytes), 1)
	got, err := decodeReliefConfig(c)
	require.NoError(t, err)
	decodedBytes, err := json.Marshal(got)
	require.NoError(t, err)
	require.JSONEq(t, string(validBytes), string(decodedBytes))

	for _, field := range fields {
		t.Run("missing "+field, func(t *testing.T) {
			partial := make(map[string]any, len(validFields)-1)
			for name, value := range validFields {
				if name != field {
					partial[name] = value
				}
			}
			body, marshalErr := json.Marshal(partial)
			require.NoError(t, marshalErr)
			c, _ := newReliefTestContext(http.MethodPut, "/api/v1/admin/relief/settings", string(body), 1)
			_, decodeErr := decodeReliefConfig(c)
			require.Error(t, decodeErr)
		})
	}

	for _, tc := range []struct {
		name string
		body string
	}{
		{"null", `{"enabled":null,"threshold_cents":0,"principal_cents":0,"interest_bps":0,"term_days":0,"cooldown_days":0,"min_account_days":0,"daily_cap_cents":0,"reserve_cents":0}`},
		{"extra field", `{"enabled":false,"threshold_cents":0,"principal_cents":0,"interest_bps":0,"term_days":0,"cooldown_days":0,"min_account_days":0,"daily_cap_cents":0,"reserve_cents":0,"extra":0}`},
		{"duplicate field", `{"enabled":false,"enabled":false,"threshold_cents":0,"principal_cents":0,"interest_bps":0,"term_days":0,"cooldown_days":0,"min_account_days":0,"daily_cap_cents":0,"reserve_cents":0}`},
		{"trailing json", string(validBytes) + ` {}`},
		{"wrong enabled type", `{"enabled":0,"threshold_cents":0,"principal_cents":0,"interest_bps":0,"term_days":0,"cooldown_days":0,"min_account_days":0,"daily_cap_cents":0,"reserve_cents":0}`},
		{"fractional integer", `{"enabled":false,"threshold_cents":1.5,"principal_cents":0,"interest_bps":0,"term_days":0,"cooldown_days":0,"min_account_days":0,"daily_cap_cents":0,"reserve_cents":0}`},
		{"string integer", `{"enabled":false,"threshold_cents":"0","principal_cents":0,"interest_bps":0,"term_days":0,"cooldown_days":0,"min_account_days":0,"daily_cap_cents":0,"reserve_cents":0}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := newReliefTestContext(http.MethodPut, "/api/v1/admin/relief/settings", tc.body, 1)
			_, decodeErr := decodeReliefConfig(c)
			require.Error(t, decodeErr)
		})
	}
}

func TestParseReliefAdminQuery(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		wantPage   int
		wantSize   int
		wantStatus string
		wantErr    bool
	}{
		{name: "defaults", query: "", wantPage: 1, wantSize: 20, wantStatus: "all"},
		{name: "pagination and filter", query: "?page=2&page_size=100&status=overdue", wantPage: 2, wantSize: 100, wantStatus: "overdue"},
		{name: "active", query: "?status=active", wantPage: 1, wantSize: 20, wantStatus: "active"},
		{name: "closed", query: "?status=closed", wantPage: 1, wantSize: 20, wantStatus: "closed"},
		{name: "zero page", query: "?page=0", wantErr: true},
		{name: "negative page", query: "?page=-1", wantErr: true},
		{name: "non-numeric page", query: "?page=abc", wantErr: true},
		{name: "empty page", query: "?page=", wantErr: true},
		{name: "overflow page", query: "?page=999999999999999999999999", wantErr: true},
		{name: "offset overflow", query: "?page=" + strconv.Itoa(math.MaxInt/20+1), wantErr: true},
		{name: "zero size", query: "?page_size=0", wantErr: true},
		{name: "size too large", query: "?page_size=101", wantErr: true},
		{name: "negative size", query: "?page_size=-1", wantErr: true},
		{name: "empty size", query: "?page_size=", wantErr: true},
		{name: "invalid status", query: "?status=pending", wantErr: true},
		{name: "empty status", query: "?status=", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, _ := newReliefTestContext(http.MethodGet, "/api/v1/admin/relief"+tt.query, "", 1)
			page, pageSize, status, err := parseReliefAdminQuery(c)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantPage, page)
			require.Equal(t, tt.wantSize, pageSize)
			require.Equal(t, tt.wantStatus, status)
		})
	}
}

func TestReliefInvalidRequestsUseServiceErrors(t *testing.T) {
	h := NewReliefHandler(nil)

	t.Run("borrow", func(t *testing.T) {
		c, recorder := newReliefTestContext(http.MethodPost, "/api/v1/relief/borrow", `{"accepted":true}`, 7)
		h.Borrow(c)
		assertReliefError(t, recorder, service.ErrReliefRequest)
	})

	t.Run("repay", func(t *testing.T) {
		c, recorder := newReliefTestContext(http.MethodPost, "/api/v1/relief/repay", `{"loan_id":1}`, 7)
		h.Repay(c)
		assertReliefError(t, recorder, service.ErrReliefRequest)
	})

	t.Run("admin", func(t *testing.T) {
		c, recorder := newReliefTestContext(http.MethodGet, "/api/v1/admin/relief?page_size=101", "", 1)
		h.Admin(c)
		assertReliefError(t, recorder, service.ErrReliefRequest)
	})

	t.Run("settings", func(t *testing.T) {
		c, recorder := newReliefTestContext(http.MethodPut, "/api/v1/admin/relief/settings", `{"enabled":true}`, 1)
		h.SaveConfig(c)
		assertReliefError(t, recorder, service.ErrReliefConfig)
	})
}

func assertReliefError(t *testing.T, recorder *httptest.ResponseRecorder, want error) {
	t.Helper()
	statusCode, wantBody := infraerrors.ToHTTP(want)
	require.Equal(t, statusCode, recorder.Code)
	var got response.Response
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &got))
	require.Equal(t, wantBody.Message, got.Message)
	require.Equal(t, wantBody.Reason, got.Reason)
}
