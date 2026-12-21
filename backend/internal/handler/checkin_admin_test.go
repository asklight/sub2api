package handler

import (
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"net/http/httptest"
	"testing"
)

func TestCheckinAdminRejectsBadQueriesBeforeReading(t *testing.T) {
	h := NewCheckinHandler(service.NewCheckinService(nil, nil, nil))
	router := gin.New()
	router.GET("/overview", h.AdminOverview)
	router.GET("/users/:id/records", h.AdminHistory)
	for _, path := range []string{
		"/overview?date=2026-02-29", "/overview?date=9999-12-31", "/overview?date=0000-01-01",
		"/overview?filter=bad", "/overview?search=%00", "/overview?page=0", "/overview?page=abc", "/overview?page_size=101",
		"/overview?page=999999999999999999999", "/users/0/records", "/users/abc/records", "/users/-2/records", "/users/1/records?page=-1",
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 400 {
			t.Errorf("%s: got %d", path, w.Code)
		}
	}
}
