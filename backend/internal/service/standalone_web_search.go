package service

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/websearch"
)

const (
	StandaloneWebSearchModel       = "tavily-search"
	StandaloneWebSearchProviderKey = "standalone_search_provider"
	StandaloneWebSearchProvider    = "tavily_mcp"
)

var ErrStandaloneSearchUnavailable = errors.New("standalone web search is not configured or is disabled")

// StandaloneWebSearchAccount finds the explicitly configured shared search
// provider. It is intentionally unschedulable and never enters model pools.
func (s *GatewayService) StandaloneWebSearchAccount(ctx context.Context) (*Account, error) {
	accounts, err := s.accountRepo.FindByExtraField(ctx, StandaloneWebSearchProviderKey, StandaloneWebSearchProvider)
	if err != nil {
		return nil, ErrStandaloneSearchUnavailable
	}
	sort.Slice(accounts, func(i, j int) bool { return accounts[i].ID < accounts[j].ID })
	for i := range accounts {
		a := &accounts[i]
		if a.Platform != PlatformOpenAI || a.Type != AccountTypeAPIKey || a.Status != StatusActive || a.Schedulable ||
			(a.ExpiresAt != nil && !a.ExpiresAt.After(time.Now())) {
			continue
		}
		if _, err := websearch.NewTavilyMCPProvider(a.GetCredential("base_url"), a.GetCredential("api_key"), ""); err == nil {
			return a, nil
		}
	}
	return nil, ErrStandaloneSearchUnavailable
}

func (s *GatewayService) SearchStandaloneWeb(ctx context.Context, account *Account, query string, count int) (*websearch.SearchResponse, error) {
	if account == nil || account.Extra[StandaloneWebSearchProviderKey] != StandaloneWebSearchProvider {
		return nil, ErrStandaloneSearchUnavailable
	}
	proxyURL := ""
	if account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}
	provider, err := websearch.NewTavilyMCPProvider(account.GetCredential("base_url"), account.GetCredential("api_key"), proxyURL)
	if err != nil {
		return nil, err
	}
	return provider.Search(ctx, websearch.SearchRequest{Query: query, MaxResults: count})
}
