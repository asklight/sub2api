package handler

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type CheckinHandler struct{ svc *service.CheckinService }

func NewCheckinHandler(svc *service.CheckinService) *CheckinHandler { return &CheckinHandler{svc: svc} }

func checkinAdminQuery(c *gin.Context) service.CheckinAdminQuery {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	return service.CheckinAdminQuery{Page: page, PageSize: size, Date: c.Query("date"), Filter: c.Query("filter"), Search: c.Query("search")}
}

func (h *CheckinHandler) AdminOverview(c *gin.Context) {
	result, err := h.svc.AdminOverview(c.Request.Context(), checkinAdminQuery(c))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *CheckinHandler) AdminHistory(c *gin.Context) {
	uid, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.ErrorFrom(c, service.ErrCheckinQuery)
		return
	}
	result, err := h.svc.AdminHistory(c.Request.Context(), uid, checkinAdminQuery(c))
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, result)
}

func (h *CheckinHandler) Status(c *gin.Context) {
	s, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	v, err := h.svc.Status(c.Request.Context(), s.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, v)
}
func (h *CheckinHandler) Calendar(c *gin.Context) {
	s, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	v, err := h.svc.Calendar(c.Request.Context(), s.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"records": v})
}
func (h *CheckinHandler) Normal(c *gin.Context) { h.claim(c, "normal") }
func (h *CheckinHandler) Luck(c *gin.Context)   { h.claim(c, "luck") }
func (h *CheckinHandler) claim(c *gin.Context, mode string) {
	s, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req service.CheckinRequest
	if mode == "luck" {
		if err := c.ShouldBindJSON(&req); err != nil {
			response.BadRequest(c, "Invalid check-in request")
			return
		}
	}
	v, err := h.svc.Claim(c.Request.Context(), s.UserID, mode, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, v)
}
func (h *CheckinHandler) GetConfig(c *gin.Context) {
	v, err := h.svc.Config(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, v)
}
func (h *CheckinHandler) SaveConfig(c *gin.Context) {
	var req service.CheckinConfig
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid check-in settings")
		return
	}
	if err := h.svc.SaveConfig(c.Request.Context(), req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}
