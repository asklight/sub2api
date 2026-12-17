package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type standaloneSearchAccountRepo struct {
	AccountRepository
	accounts []Account
}

func (r *standaloneSearchAccountRepo) FindByExtraField(_ context.Context, key string, value any) ([]Account, error) {
	if key != StandaloneWebSearchProviderKey || value != StandaloneWebSearchProvider {
		return nil, nil
	}
	return r.accounts, nil
}

func TestStandaloneWebSearchAccountIsExplicitAndOutsideChatPool(t *testing.T) {
	account := Account{ID: 90, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: false,
		Credentials: map[string]any{"base_url": "https://search.example/mcp", "api_key": "provider-test-key"},
		Extra:       map[string]any{StandaloneWebSearchProviderKey: StandaloneWebSearchProvider}}
	repo := &standaloneSearchAccountRepo{accounts: []Account{account}}
	svc := &GatewayService{accountRepo: repo}
	selected, err := svc.StandaloneWebSearchAccount(context.Background())
	require.NoError(t, err)
	require.EqualValues(t, 90, selected.ID)
	require.False(t, selected.Schedulable)
	repo.accounts[0].Schedulable = true
	_, err = svc.StandaloneWebSearchAccount(context.Background())
	require.ErrorIs(t, err, ErrStandaloneSearchUnavailable)
	repo.accounts[0].Schedulable = false
	repo.accounts[0].Status = "disabled"
	_, err = svc.StandaloneWebSearchAccount(context.Background())
	require.ErrorIs(t, err, ErrStandaloneSearchUnavailable)
	repo.accounts = nil
	_, err = svc.StandaloneWebSearchAccount(context.Background())
	require.ErrorIs(t, err, ErrStandaloneSearchUnavailable)
}

func TestStandaloneWebSearchBillsOnlyTheConfiguredSearchPrice(t *testing.T) {
	price := 2.0
	svc := &GatewayService{billingService: &BillingService{}}
	cost := svc.calculateRecordUsageCost(context.Background(),
		&ForwardResult{Model: StandaloneWebSearchModel, SearchCount: 1, StandaloneSearch: true},
		&APIKey{Group: &Group{SearchPricePer1k: &price}}, StandaloneWebSearchModel, 1.5, 1.5, time.Now())
	require.InDelta(t, 0.002, cost.TotalCost, 1e-12)
	require.InDelta(t, 0.003, cost.ActualCost, 1e-12)
	require.Equal(t, string(BillingModePerRequest), cost.BillingMode)
	price = 0
	cost = svc.calculateRecordUsageCost(context.Background(),
		&ForwardResult{Model: StandaloneWebSearchModel, SearchCount: 1, StandaloneSearch: true},
		&APIKey{Group: &Group{SearchPricePer1k: &price}}, StandaloneWebSearchModel, 1, 1, time.Now())
	require.Zero(t, cost.TotalCost)
	require.Zero(t, cost.ActualCost)
}
