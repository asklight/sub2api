package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ip"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type standaloneSearchRequest struct {
	Query       string `json:"query"`
	Count       *int   `json:"count"`
	NeedContent bool   `json:"need_content"`
	OriQuestion string `json:"ori_question"`
}

type standaloneSearchResult struct {
	URL     string  `json:"url"`
	Title   string  `json:"title"`
	Snippet string  `json:"snippet"`
	Summary string  `json:"summary,omitempty"`
	Date    *string `json:"date"`
}

// StandaloneWebSearch implements the DeepSeek Search API contract consumed by
// DSH. Search credentials stay on the server; callers use their normal site key.
func (h *GatewayHandler) StandaloneWebSearch(c *gin.Context) {
	fail := func(status int, kind, message string) {
		c.JSON(status, gin.H{"error": gin.H{"type": kind, "message": message}})
	}
	apiKey, ok := middleware2.GetAPIKeyFromContext(c)
	if !ok || apiKey == nil || apiKey.User == nil || apiKey.Group == nil {
		fail(http.StatusUnauthorized, "authentication_error", "A valid grouped API key is required")
		return
	}
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok {
		fail(http.StatusUnauthorized, "authentication_error", "User context is required")
		return
	}
	var req standaloneSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(http.StatusBadRequest, "invalid_request_error", "A JSON search request is required")
		return
	}
	req.Query = strings.TrimSpace(req.Query)
	if req.Query == "" || utf8.RuneCountInString(req.Query) > 4096 {
		fail(http.StatusBadRequest, "invalid_request_error", "query must contain between 1 and 4096 characters")
		return
	}
	count := 10
	if req.Count != nil {
		count = *req.Count
	}
	if count < 1 || count > 50 {
		fail(http.StatusBadRequest, "invalid_request_error", "count must be between 1 and 50")
		return
	}
	if req.NeedContent {
		fail(http.StatusBadRequest, "invalid_request_error", "need_content=true is not supported; use web fetch for full pages")
		return
	}
	if h.gatewayService == nil || h.billingCacheService == nil || h.concurrencyHelper == nil {
		fail(http.StatusServiceUnavailable, "service_unavailable", "Web search is unavailable")
		return
	}
	account, err := h.gatewayService.StandaloneWebSearchAccount(c.Request.Context())
	if err != nil {
		fail(http.StatusServiceUnavailable, "service_unavailable", "Web search is not configured or is disabled")
		return
	}
	setOpsRequestContext(c, service.StandaloneWebSearchModel, false)
	setOpsSelectedAccount(c, account.ID, account.Platform)
	setOpsEndpointContext(c, "/mcp", int16(service.RequestTypeSync))
	reqLog := requestLogger(c, "handler.gateway.standalone_web_search")
	auditBody, _ := json.Marshal(map[string]any{"messages": []map[string]string{{"role": "user", "content": req.Query}}})
	if decision := h.checkSecurityAudit(c, reqLog, apiKey, subject, service.ContentModerationProtocolOpenAIChat, service.StandaloneWebSearchModel, auditBody); decision != nil && !decision.AllowNextStage {
		webSearchSecurityAuditError(c, decision)
		return
	}
	userRelease, acquired, err := h.concurrencyHelper.TryAcquireUserSlot(c.Request.Context(), subject.UserID, subject.Concurrency)
	if err != nil || !acquired {
		c.Header("Retry-After", "1")
		fail(http.StatusTooManyRequests, "rate_limit_error", "User concurrency limit reached")
		return
	}
	defer userRelease()
	accountRelease, acquired, err := h.concurrencyHelper.TryAcquireAccountSlot(c.Request.Context(), account.ID, max(1, account.Concurrency))
	if err != nil || !acquired {
		c.Header("Retry-After", "1")
		fail(http.StatusTooManyRequests, "rate_limit_error", "Search provider is busy; retry shortly")
		return
	}
	defer accountRelease()
	subscription, _ := middleware2.GetSubscriptionFromContext(c)
	quotaPlatform := service.QuotaPlatform(c.Request.Context(), apiKey)
	if err := h.billingCacheService.CheckBillingEligibility(c.Request.Context(), apiKey.User, apiKey, apiKey.Group, subscription, quotaPlatform); err != nil {
		status, code, message, retryAfter := billingErrorDetails(err)
		if retryAfter > 0 {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
		}
		fail(status, code, message)
		return
	}
	pricingAt := time.Now()
	forwardResult := &service.ForwardResult{
		RequestID: "tavily-search:" + uuid.NewString(), Model: service.StandaloneWebSearchModel,
		SearchCount: 1, StandaloneSearch: true,
	}
	amount := h.gatewayService.QuoteUsageCost(c.Request.Context(), &service.RecordUsageInput{
		Result: forwardResult, APIKey: apiKey, User: apiKey.User, Account: account,
		Subscription: subscription, PricingAt: pricingAt, QuotaPlatform: quotaPlatform,
	})
	reservation, err := h.billingCacheService.ReserveFixedCharge(c.Request.Context(), apiKey.User, apiKey, apiKey.Group, subscription, amount)
	if err != nil {
		status, code, message, retryAfter := billingErrorDetails(err)
		if retryAfter > 0 {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
		}
		fail(status, code, message)
		return
	}
	if reservation != nil {
		defer reservation.HandlerDone()
		c.Request = c.Request.WithContext(service.WithInflightReservation(c.Request.Context(), reservation))
	}
	started := time.Now()
	response, err := h.gatewayService.SearchStandaloneWeb(c.Request.Context(), account, req.Query, count)
	if err != nil {
		reqLog.Warn("standalone_web_search.failed", zap.Int64("account_id", account.ID), zap.Error(err))
		fail(http.StatusBadGateway, "upstream_error", "Search provider failed; retry shortly")
		return
	}
	forwardResult.Duration = time.Since(started)
	results := make([]standaloneSearchResult, 0, len(response.Results))
	for _, result := range response.Results {
		item := standaloneSearchResult{URL: result.URL, Title: result.Title, Snippet: result.Snippet, Summary: result.Snippet}
		if result.PageAge != "" {
			date := result.PageAge
			item.Date = &date
		}
		results = append(results, item)
	}
	userAgent, clientIP := c.GetHeader("User-Agent"), ip.GetClientIP(c)
	payloadHash := service.HashUsageRequestPayload([]byte(req.Query))
	h.submitMandatoryUsageRecordTask(c.Request.Context(), func(ctx context.Context) {
		if err := h.gatewayService.RecordUsage(ctx, &service.RecordUsageInput{
			Result: forwardResult, PricingAt: pricingAt,
			APIKey: apiKey, User: apiKey.User, Account: account, Subscription: subscription,
			InboundEndpoint: EndpointToolsSearch, UpstreamEndpoint: "/mcp", UserAgent: userAgent, IPAddress: clientIP,
			RequestPayloadHash: payloadHash, APIKeyService: h.apiKeyService, QuotaPlatform: quotaPlatform,
		}); err != nil {
			logger.L().Error("standalone_web_search.record_usage_failed", zap.Int64("api_key_id", apiKey.ID), zap.Error(err))
		}
	})
	c.JSON(http.StatusOK, gin.H{"query": req.Query, "results": results, "provider": "tavily"})
}
