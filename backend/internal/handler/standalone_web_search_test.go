package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestStandaloneWebSearchValidatesBeforeProviderAccess(t *testing.T) {
	for _, tc := range []struct {
		body          string
		authenticated bool
		want          int
	}{
		{`{"query":"test"}`, false, http.StatusUnauthorized},
		{`{`, true, http.StatusBadRequest},
		{`{"query":" "}`, true, http.StatusBadRequest},
		{`{"query":"test","count":0}`, true, http.StatusBadRequest},
		{`{"query":"test","count":51}`, true, http.StatusBadRequest},
		{`{"query":"test","need_content":true}`, true, http.StatusBadRequest},
		{`{"query":"test","count":2,"need_content":false,"ori_question":"question"}`, true, http.StatusServiceUnavailable},
	} {
		t.Run(tc.body, func(t *testing.T) {
			router := gin.New()
			router.POST("/v1/tools/search", func(c *gin.Context) {
				if tc.authenticated {
					c.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{User: &service.User{ID: 1}, Group: &service.Group{ID: 1}})
					c.Set(string(middleware2.ContextKeyUser), middleware2.AuthSubject{UserID: 1, Concurrency: 2})
				}
				(&GatewayHandler{}).StandaloneWebSearch(c)
			})
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPost, "/v1/tools/search", strings.NewReader(tc.body))
			r.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, r)
			require.Equal(t, tc.want, w.Code, w.Body.String())
		})
	}
}
