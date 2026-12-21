package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const maxReliefJSONBodyBytes int64 = 16 << 10

var (
	reliefBorrowFields = []string{"request_id", "terms_key", "accepted"}
	reliefRepayFields  = []string{"request_id", "loan_id", "amount_cents"}
	reliefConfigFields = []string{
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
)

type ReliefHandler struct{ svc *service.ReliefService }

func NewReliefHandler(svc *service.ReliefService) *ReliefHandler {
	return &ReliefHandler{svc: svc}
}

func reliefSubject(c *gin.Context) (int64, bool) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return 0, false
	}
	return subject.UserID, true
}

func (h *ReliefHandler) Status(c *gin.Context) {
	uid, ok := reliefSubject(c)
	if !ok {
		return
	}
	value, err := h.svc.Status(c.Request.Context(), uid)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, value)
}

func (h *ReliefHandler) Borrow(c *gin.Context) {
	uid, ok := reliefSubject(c)
	if !ok {
		return
	}
	req, err := decodeReliefBorrowRequest(c)
	if err != nil {
		response.ErrorFrom(c, service.ErrReliefRequest)
		return
	}
	value, err := h.svc.Borrow(c.Request.Context(), uid, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, value)
}

func (h *ReliefHandler) Repay(c *gin.Context) {
	uid, ok := reliefSubject(c)
	if !ok {
		return
	}
	req, err := decodeReliefRepayRequest(c)
	if err != nil {
		response.ErrorFrom(c, service.ErrReliefRequest)
		return
	}
	value, err := h.svc.Repay(c.Request.Context(), uid, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, value)
}

func (h *ReliefHandler) Admin(c *gin.Context) {
	page, pageSize, status, err := parseReliefAdminQuery(c)
	if err != nil {
		response.ErrorFrom(c, service.ErrReliefRequest)
		return
	}
	value, err := h.svc.Admin(c.Request.Context(), page, pageSize, status)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, value)
}

func (h *ReliefHandler) SaveConfig(c *gin.Context) {
	req, err := decodeReliefConfig(c)
	if err != nil {
		response.ErrorFrom(c, service.ErrReliefConfig)
		return
	}
	if err := h.svc.SaveConfig(c.Request.Context(), req); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, req)
}

func decodeReliefBorrowRequest(c *gin.Context) (service.ReliefBorrowRequest, error) {
	var req service.ReliefBorrowRequest
	err := decodeReliefJSONObject(c, &req, reliefBorrowFields...)
	return req, err
}

func decodeReliefRepayRequest(c *gin.Context) (service.ReliefRepayRequest, error) {
	var req service.ReliefRepayRequest
	err := decodeReliefJSONObject(c, &req, reliefRepayFields...)
	return req, err
}

func decodeReliefConfig(c *gin.Context) (service.ReliefConfig, error) {
	var req service.ReliefConfig
	err := decodeReliefJSONObject(c, &req, reliefConfigFields...)
	return req, err
}

func decodeReliefJSONObject(c *gin.Context, dst any, requiredFields ...string) error {
	if c.Request == nil || c.Request.Body == nil {
		return errors.New("relief request body is required")
	}
	payload, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxReliefJSONBodyBytes))
	if err != nil {
		return err
	}
	payload = bytes.TrimSpace(payload)
	if len(payload) == 0 || payload[0] != '{' {
		return errors.New("relief request must be a JSON object")
	}
	if err := validateReliefJSONObject(payload, requiredFields); err != nil {
		return err
	}

	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("relief request has trailing JSON data")
	}
	return nil
}

func validateReliefJSONObject(payload []byte, requiredFields []string) error {
	decoder := json.NewDecoder(bytes.NewReader(payload))
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	if delim, ok := token.(json.Delim); !ok || delim != '{' {
		return errors.New("relief request must be a JSON object")
	}

	required := make(map[string]struct{}, len(requiredFields))
	for _, field := range requiredFields {
		required[field] = struct{}{}
	}
	seen := make(map[string]struct{}, len(requiredFields))
	for decoder.More() {
		token, err = decoder.Token()
		if err != nil {
			return err
		}
		field, ok := token.(string)
		if !ok {
			return errors.New("relief request field must be a string")
		}
		if _, ok := required[field]; !ok {
			return errors.New("relief request has an extra field")
		}
		if _, ok := seen[field]; ok {
			return errors.New("relief request has a duplicate field")
		}
		seen[field] = struct{}{}

		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return err
		}
		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return errors.New("relief request field must not be null")
		}
	}
	token, err = decoder.Token()
	if err != nil {
		return err
	}
	if delim, ok := token.(json.Delim); !ok || delim != '}' {
		return errors.New("relief request must be a JSON object")
	}
	if len(seen) != len(requiredFields) {
		return errors.New("relief request is missing a required field")
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("relief request has trailing JSON data")
	}
	return nil
}

func parseReliefAdminQuery(c *gin.Context) (int, int, string, error) {
	page := 1
	pageSize := 20
	status := "all"

	if raw, ok := c.GetQuery("page_size"); ok {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			return 0, 0, "", errors.New("invalid relief page_size")
		}
		pageSize = value
	}
	if raw, ok := c.GetQuery("page"); ok {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > math.MaxInt/pageSize {
			return 0, 0, "", errors.New("invalid relief page")
		}
		page = value
	}
	if raw, ok := c.GetQuery("status"); ok {
		switch raw {
		case "all", "active", "overdue", "closed":
			status = raw
		default:
			return 0, 0, "", errors.New("invalid relief status")
		}
	}
	return page, pageSize, status, nil
}
