package handler

import (
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type SlotHandler struct{ svc *service.SlotService }

func NewSlotHandler(svc *service.SlotService) *SlotHandler { return &SlotHandler{svc: svc} }
func slotSubject(c *gin.Context) (int64, bool) {
	s, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return 0, false
	}
	return s.UserID, true
}
func (h *SlotHandler) Status(c *gin.Context) {
	uid, ok := slotSubject(c)
	if !ok {
		return
	}
	v, e := h.svc.Status(c.Request.Context(), uid)
	if e != nil {
		response.ErrorFrom(c, e)
		return
	}
	response.Success(c, v)
}
func (h *SlotHandler) Spin(c *gin.Context) {
	uid, ok := slotSubject(c)
	if !ok {
		return
	}
	var req struct {
		Tier      string `json:"tier" binding:"required"`
		RequestID string `json:"request_id" binding:"required"`
	}
	if e := c.ShouldBindJSON(&req); e != nil {
		response.ErrorFrom(c, service.ErrSlotRequest)
		return
	}
	v, e := h.svc.Spin(c.Request.Context(), uid, req.Tier, req.RequestID)
	if e != nil {
		response.ErrorFrom(c, e)
		return
	}
	response.Success(c, v)
}
func (h *SlotHandler) Settle(c *gin.Context) {
	uid, ok := slotSubject(c)
	if !ok {
		return
	}
	id, e := strconv.ParseInt(c.Param("id"), 10, 64)
	if e != nil || id <= 0 {
		response.ErrorFrom(c, service.ErrSlotRequest)
		return
	}
	var req struct {
		Action string `json:"action" binding:"required"`
	}
	if e = c.ShouldBindJSON(&req); e != nil {
		response.ErrorFrom(c, service.ErrSlotRequest)
		return
	}
	v, e := h.svc.Settle(c.Request.Context(), uid, id, req.Action)
	if e != nil {
		response.ErrorFrom(c, e)
		return
	}
	response.Success(c, v)
}
func (h *SlotHandler) GetConfig(c *gin.Context) {
	v, e := h.svc.Config(c.Request.Context())
	if e != nil {
		response.ErrorFrom(c, e)
		return
	}
	response.Success(c, v)
}
func (h *SlotHandler) SaveConfig(c *gin.Context) {
	var req service.SlotConfig
	if e := c.ShouldBindJSON(&req); e != nil {
		response.ErrorFrom(c, service.ErrSlotConfig)
		return
	}
	if e := h.svc.SaveConfig(c.Request.Context(), req); e != nil {
		response.ErrorFrom(c, e)
		return
	}
	response.Success(c, req)
}
func (h *SlotHandler) Stats(c *gin.Context) {
	v, e := h.svc.Stats(c.Request.Context(), c.Query("range"))
	if e != nil {
		response.ErrorFrom(c, e)
		return
	}
	response.Success(c, v)
}
