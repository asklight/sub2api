package websearch

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestTavilyMCPSearchUsesProviderCredentialAndStructuredSources(t *testing.T) {
	const token = "test-provider-secret"
	var calls atomic.Int32
	server := mcp.NewServer(&mcp.Implementation{Name: "test-tavily", Version: "1.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "tavily_search", InputSchema: map[string]any{"type": "object"}},
		func(_ context.Context, _ *mcp.CallToolRequest, args map[string]any) (*mcp.CallToolResult, any, error) {
			calls.Add(1)
			require.Equal(t, "test query", args["query"])
			require.EqualValues(t, 20, args["max_results"])
			require.Equal(t, "basic", args["search_depth"])
			require.Equal(t, false, args["include_answer"])
			return &mcp.CallToolResult{StructuredContent: map[string]any{"results": []map[string]any{
				{"url": "https://example.com/source", "title": "Verified source", "content": "Actual search excerpt", "published_date": "2026-12-09"},
			}}}, nil, nil
		})
	transport := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	httpServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer "+token, r.Header.Get("Authorization"))
		transport.ServeHTTP(w, r)
	}))
	defer httpServer.Close()
	provider, err := NewTavilyMCPProvider(httpServer.URL, token, "")
	require.NoError(t, err)
	provider.client.Transport.(*tavilyMCPBearerTransport).base = httpServer.Client().Transport
	response, err := provider.Search(context.Background(), SearchRequest{Query: "test query", MaxResults: 50})
	require.NoError(t, err)
	require.EqualValues(t, 1, calls.Load())
	require.Equal(t, "test query", response.Query)
	require.Equal(t, []SearchResult{{URL: "https://example.com/source", Title: "Verified source", Snippet: "Actual search excerpt", PageAge: "2026-12-09"}}, response.Results)
}

func TestTavilyMCPSearchRejectsRedirectWithoutForwardingToken(t *testing.T) {
	var redirected atomic.Bool
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { redirected.Store(true) }))
	defer target.Close()
	origin := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer origin.Close()
	p, err := NewTavilyMCPProvider(origin.URL, "test-secret", "")
	require.NoError(t, err)
	p.client.Transport.(*tavilyMCPBearerTransport).base = origin.Client().Transport
	_, err = p.Search(context.Background(), SearchRequest{Query: "query"})
	require.Error(t, err)
	require.NotContains(t, err.Error(), "test-secret")
	require.False(t, redirected.Load())
}

func TestDecodeTavilyMCPSearchRequiresResultsAndCapsSafeSources(t *testing.T) {
	for _, body := range []string{`{}`, `{"results":null}`, `{"error":"quota exceeded"}`, `{"results":[],"error":"quota exceeded"}`} {
		_, err := decodeTavilyMCPSearch([]byte(body), "q", 2)
		require.Error(t, err)
	}
	response, err := decodeTavilyMCPSearch([]byte(`{"results":[
		{"url":"javascript:alert(1)"},
		{"url":"https://example.com/1","content":"one"},
		{"url":"https://example.com/1","content":"duplicate"},
		{"url":"https://example.com/2","content":"two"},
		{"url":"https://example.com/3","content":"three"}
	]}`), "q", 2)
	require.NoError(t, err)
	require.Len(t, response.Results, 2)
	require.Equal(t, "two", response.Results[1].Snippet)
	response, err = decodeTavilyMCPSearch([]byte(`{"results":[]}`), "q", 2)
	require.NoError(t, err)
	require.Empty(t, response.Results)
}

func TestTavilyMCPRejectsUnsafeEndpointsAndMissingCredentials(t *testing.T) {
	for _, endpoint := range []string{"http://example.com/mcp", "https://user:password@example.com/mcp", "https://example.com/mcp?api_key=secret", "https://example.com/mcp#fragment", "not-a-url"} {
		_, err := NewTavilyMCPProvider(endpoint, "test-secret", "")
		require.Error(t, err)
		require.NotContains(t, err.Error(), "password")
	}
	_, err := NewTavilyMCPProvider("https://example.com/mcp", "", "")
	require.Error(t, err)
}
