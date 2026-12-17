package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TavilyMCPProvider calls an administrator-configured Tavily MCP server. The
// token belongs to the search provider, never to the caller's model account.
type TavilyMCPProvider struct {
	endpoint string
	token    string
	client   *http.Client
}

func NewTavilyMCPProvider(endpoint, token, proxyURL string) (*TavilyMCPProvider, error) {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("tavily MCP: a credential-free HTTPS endpoint is required")
	}
	token = strings.TrimSpace(token)
	if token == "" || strings.ContainsAny(token, "\r\n") {
		return nil, errors.New("tavily MCP: invalid provider credential")
	}
	client, err := newHTTPClient(proxyURL)
	if err != nil {
		return nil, errors.New("tavily MCP: invalid provider proxy")
	}
	client.Timeout = 45 * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	client.Transport = &tavilyMCPBearerTransport{base: client.Transport, origin: u.Scheme + "://" + u.Host, token: token}
	return &TavilyMCPProvider{endpoint: u.String(), token: token, client: client}, nil
}

type tavilyMCPBearerTransport struct {
	base   http.RoundTripper
	origin string
	token  string
}

func (t *tavilyMCPBearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme+"://"+req.URL.Host != t.origin {
		return nil, errors.New("tavily MCP: cross-origin credential forwarding refused")
	}
	req = req.Clone(req.Context())
	req.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(req)
}

func (t *tavilyMCPBearerTransport) CloseIdleConnections() {
	if closer, ok := t.base.(interface{ CloseIdleConnections() }); ok {
		closer.CloseIdleConnections()
	}
}

func (p *TavilyMCPProvider) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	defer p.client.CloseIdleConnections()
	if strings.TrimSpace(req.Query) == "" {
		return nil, errors.New("tavily MCP: query is required")
	}
	maxResults := req.MaxResults
	if maxResults <= 0 {
		maxResults = defaultMaxResults
	}
	// Tavily supports at most 20 results; DeepSeek clients may request up to 50.
	if maxResults > 20 {
		maxResults = 20
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "sub2api-web-search", Version: "1.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: p.endpoint, HTTPClient: p.client}, nil)
	if err != nil {
		return nil, p.safeError("connect", err)
	}
	defer func() { _ = session.Close() }()
	called, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "tavily_search",
		Arguments: map[string]any{
			"query": req.Query, "max_results": maxResults,
			"search_depth": "basic", "include_answer": false,
		},
	})
	if err != nil {
		return nil, p.safeError("search", err)
	}
	if called.IsError {
		return nil, errors.New("tavily MCP: provider rejected the search")
	}
	// Servers may return structuredContent, JSON in a text block, or both.
	if called.StructuredContent != nil {
		encoded, err := json.Marshal(called.StructuredContent)
		if err == nil {
			return decodeTavilyMCPSearch(encoded, req.Query, maxResults)
		}
	}
	for _, block := range called.Content {
		if text, ok := block.(*mcp.TextContent); ok && json.Valid([]byte(text.Text)) {
			return decodeTavilyMCPSearch([]byte(text.Text), req.Query, maxResults)
		}
	}
	return nil, errors.New("tavily MCP: response contains no structured search results")
}

func (p *TavilyMCPProvider) safeError(stage string, err error) error {
	return fmt.Errorf("tavily MCP: %s: %s", stage, strings.ReplaceAll(err.Error(), p.token, "[redacted]"))
}

func decodeTavilyMCPSearch(body []byte, query string, maxResults int) (*SearchResponse, error) {
	var raw struct {
		Results *[]struct {
			URL           string `json:"url"`
			Title         string `json:"title"`
			Content       string `json:"content"`
			PublishedDate string `json:"published_date"`
		} `json:"results"`
		Error json.RawMessage `json:"error"`
	}
	if len(body) > maxResponseSize || json.Unmarshal(body, &raw) != nil || raw.Results == nil || (len(raw.Error) > 0 && string(raw.Error) != "null") {
		return nil, errors.New("tavily MCP: invalid search results")
	}
	results := make([]SearchResult, 0, min(len(*raw.Results), maxResults))
	seen := make(map[string]bool)
	for _, item := range *raw.Results {
		u, err := url.Parse(item.URL)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || seen[item.URL] {
			continue
		}
		seen[item.URL] = true
		results = append(results, SearchResult{URL: item.URL, Title: item.Title, Snippet: item.Content, PageAge: item.PublishedDate})
		if len(results) >= maxResults {
			break
		}
	}
	return &SearchResponse{Query: query, Results: results}, nil
}
