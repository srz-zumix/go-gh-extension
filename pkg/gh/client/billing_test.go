package client

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/google/go-github/v93/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubRoundTripper serves responses from a handler without opening a listening socket.
type stubRoundTripper struct {
	handler func(*http.Request) (int, string)
}

func (s stubRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	status, body := s.handler(req)
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(bytes.NewBufferString(body)),
		Request:    req,
	}, nil
}

func newStubClient(t *testing.T, handler func(*http.Request) (int, string)) *GitHubClient {
	t.Helper()
	return newTestClient(t, "https://api.github.com/", stubRoundTripper{handler: handler})
}

func TestBillingUsageOptionsToUsageReportOptions(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		var opts *BillingUsageOptions
		got := opts.toUsageReportOptions()
		require.NotNil(t, got)
		assert.Nil(t, got.Year)
		assert.Nil(t, got.Month)
		assert.Nil(t, got.Day)
		assert.Nil(t, got.Hour)
	})

	t.Run("zero values are omitted", func(t *testing.T) {
		got := (&BillingUsageOptions{Year: 2025}).toUsageReportOptions()
		assert.Equal(t, 2025, got.GetYear())
		assert.Nil(t, got.Month)
		assert.Nil(t, got.Day)
		assert.Nil(t, got.Hour)
	})

	t.Run("all values", func(t *testing.T) {
		got := (&BillingUsageOptions{Year: 2025, Month: 3, Day: 4, Hour: github.Ptr(0)}).toUsageReportOptions()
		assert.Equal(t, 2025, got.GetYear())
		assert.Equal(t, 3, got.GetMonth())
		assert.Equal(t, 4, got.GetDay())
		require.NotNil(t, got.Hour)
		assert.Equal(t, 0, got.GetHour())
	})
}

func TestGetUsageReport(t *testing.T) {
	opts := &BillingUsageOptions{Year: 2025, Month: 3, Day: 4, Hour: github.Ptr(5), CostCenterID: "cc-1"}
	for _, tc := range []struct {
		name  string
		path  string
		query map[string]string
		call  func(g *GitHubClient) (any, error)
	}{
		{
			name:  "org",
			path:  "/organizations/example/settings/billing/usage",
			query: map[string]string{"year": "2025", "month": "3", "day": "4", "hour": "5", "cost_center_id": ""},
			call: func(g *GitHubClient) (any, error) {
				return g.GetOrgUsageReport(context.Background(), "example", opts)
			},
		},
		{
			name:  "user",
			path:  "/users/example/settings/billing/usage",
			query: map[string]string{"year": "2025", "month": "3", "day": "4", "hour": "5", "cost_center_id": ""},
			call: func(g *GitHubClient) (any, error) {
				return g.GetUserUsageReport(context.Background(), "example", opts)
			},
		},
		{
			name:  "enterprise",
			path:  "/enterprises/example/settings/billing/usage",
			query: map[string]string{"year": "2025", "month": "3", "day": "4", "hour": "", "cost_center_id": "cc-1"},
			call: func(g *GitHubClient) (any, error) {
				return g.GetEnterpriseUsageReport(context.Background(), "example", opts)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, fail := range []bool{false, true} {
				t.Run(fmt.Sprintf("fail=%v", fail), func(t *testing.T) {
					client := newStubClient(t, func(r *http.Request) (int, string) {
						assert.Equal(t, tc.path, r.URL.Path)
						for k, want := range tc.query {
							assert.Equal(t, want, r.URL.Query().Get(k), "query %q", k)
						}
						if fail {
							return http.StatusForbidden, `{"message":"forbidden"}`
						}
						return http.StatusOK, `{"usageItems":[{"product":"actions","netAmount":1.5}]}`
					})
					got, err := tc.call(client)
					if fail {
						require.Error(t, err)
						assert.IsType(t, &github.ErrorResponse{}, err)
						return
					}
					require.NoError(t, err)
					assert.NotNil(t, got)
				})
			}
		})
	}
}

func TestUsageSummaryFromReport(t *testing.T) {
	t.Run("nil report yields empty summary", func(t *testing.T) {
		got := usageSummaryFromReport(nil)
		require.NotNil(t, got)
		assert.Equal(t, BillingUsageSummary{}, *got)
	})

	t.Run("all fields are copied", func(t *testing.T) {
		month, day := 5, 6
		report := &github.UsageSummaryReport{
			TimePeriod:   github.UsageSummaryTimePeriod{Year: 2025, Month: &month, Day: &day},
			Organization: github.Ptr("example-org"),
			User:         github.Ptr("example-user"),
			Repository:   github.Ptr("example/repo"),
			Product:      github.Ptr("actions"),
			SKU:          github.Ptr("actions_linux"),
			UsageItems: []*github.UsageSummaryItem{{
				Product:          "actions",
				SKU:              "actions_linux",
				UnitType:         "minutes",
				PricePerUnit:     0.008,
				GrossQuantity:    200,
				GrossAmount:      1.6,
				DiscountQuantity: 100,
				DiscountAmount:   0.8,
				NetQuantity:      100,
				NetAmount:        0.8,
			}},
		}
		got := usageSummaryFromReport(report)
		require.NotNil(t, got)
		assert.Equal(t, 2025, got.TimePeriod.Year)
		require.NotNil(t, got.TimePeriod.Month)
		assert.Equal(t, 5, *got.TimePeriod.Month)
		require.NotNil(t, got.TimePeriod.Day)
		assert.Equal(t, 6, *got.TimePeriod.Day)
		require.NotNil(t, got.Organization)
		assert.Equal(t, "example-org", *got.Organization)
		require.NotNil(t, got.User)
		assert.Equal(t, "example-user", *got.User)
		require.NotNil(t, got.Repository)
		assert.Equal(t, "example/repo", *got.Repository)
		require.NotNil(t, got.Product)
		assert.Equal(t, "actions", *got.Product)
		require.NotNil(t, got.SKU)
		assert.Equal(t, "actions_linux", *got.SKU)
		assert.Nil(t, got.Enterprise)
		require.Len(t, got.UsageItems, 1)
		item := got.UsageItems[0]
		assert.Equal(t, "actions", item.Product)
		assert.Equal(t, "actions_linux", item.SKU)
		assert.Equal(t, "minutes", item.UnitType)
		assert.InDelta(t, 0.008, item.PricePerUnit, 1e-9)
		assert.InDelta(t, 200, item.GrossQuantity, 1e-9)
		assert.InDelta(t, 1.6, item.GrossAmount, 1e-9)
		assert.InDelta(t, 100, item.DiscountQuantity, 1e-9)
		assert.InDelta(t, 0.8, item.DiscountAmount, 1e-9)
		assert.InDelta(t, 100, item.NetQuantity, 1e-9)
		assert.InDelta(t, 0.8, item.NetAmount, 1e-9)
	})

	t.Run("nil and empty usage items keep their shape", func(t *testing.T) {
		assert.Nil(t, usageSummaryFromReport(&github.UsageSummaryReport{}).UsageItems)
		got := usageSummaryFromReport(&github.UsageSummaryReport{UsageItems: []*github.UsageSummaryItem{}})
		require.NotNil(t, got.UsageItems)
		assert.Empty(t, got.UsageItems)
	})

	t.Run("nil items are preserved", func(t *testing.T) {
		got := usageSummaryFromReport(&github.UsageSummaryReport{
			UsageItems: []*github.UsageSummaryItem{nil, {SKU: "actions_linux"}},
		})
		require.Len(t, got.UsageItems, 2)
		assert.Nil(t, got.UsageItems[0])
		require.NotNil(t, got.UsageItems[1])
		assert.Equal(t, "actions_linux", got.UsageItems[1].SKU)
	})
}

func TestBillingUsageSummaryOptionsToUsageSummaryOptions(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		var opts *BillingUsageSummaryOptions
		assert.Nil(t, opts.toUsageSummaryOptions())
	})

	t.Run("enterprise-only fields are dropped and the input is not mutated", func(t *testing.T) {
		in := &BillingUsageSummaryOptions{
			Year:         2025,
			Month:        3,
			Day:          4,
			CostCenterID: "cc-1",
			Organization: "example-org",
			Repository:   "example/repo",
			Product:      "actions",
			SKU:          "actions_linux",
		}
		got := in.toUsageSummaryOptions()
		require.NotNil(t, got)
		assert.Equal(t, github.UsageSummaryOptions{
			Year:       2025,
			Month:      3,
			Day:        4,
			Repository: "example/repo",
			Product:    "actions",
			SKU:        "actions_linux",
		}, *got)
		assert.Equal(t, "cc-1", in.CostCenterID)
		assert.Equal(t, "example-org", in.Organization)
	})
}

func TestGetUsageSummary(t *testing.T) {
	opts := &BillingUsageSummaryOptions{
		Year:         2025,
		Month:        3,
		Day:          4,
		CostCenterID: "cc-1",
		Organization: "example-org",
		Repository:   "example/repo",
		Product:      "actions",
		SKU:          "actions_linux",
	}
	commonQuery := map[string]string{
		"year":       "2025",
		"month":      "3",
		"day":        "4",
		"repository": "example/repo",
		"product":    "actions",
		"sku":        "actions_linux",
	}
	// cost_center_id and organization are accepted by the enterprise summary endpoint only.
	enterpriseOnlyQuery := map[string]string{
		"cost_center_id": "cc-1",
		"organization":   "example-org",
	}
	for _, tc := range []struct {
		name           string
		path           string
		wantEnterprise bool
		call           func(g *GitHubClient, opts *BillingUsageSummaryOptions) (*BillingUsageSummary, error)
	}{
		{
			name: "org",
			path: "/organizations/example/settings/billing/usage/summary",
			call: func(g *GitHubClient, o *BillingUsageSummaryOptions) (*BillingUsageSummary, error) {
				return g.GetOrgUsageSummary(context.Background(), "example", o)
			},
		},
		{
			name: "user",
			path: "/users/example/settings/billing/usage/summary",
			call: func(g *GitHubClient, o *BillingUsageSummaryOptions) (*BillingUsageSummary, error) {
				return g.GetUserUsageSummary(context.Background(), "example", o)
			},
		},
		{
			name:           "enterprise",
			path:           "/enterprises/example/settings/billing/usage/summary",
			wantEnterprise: true,
			call: func(g *GitHubClient, o *BillingUsageSummaryOptions) (*BillingUsageSummary, error) {
				return g.GetEnterpriseUsageSummary(context.Background(), "example", o)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("success", func(t *testing.T) {
				client := newStubClient(t, func(r *http.Request) (int, string) {
					assert.Equal(t, tc.path, r.URL.Path)
					for k, want := range commonQuery {
						assert.Equal(t, want, r.URL.Query().Get(k), "query %q", k)
					}
					for k, want := range enterpriseOnlyQuery {
						if tc.wantEnterprise {
							assert.Equal(t, want, r.URL.Query().Get(k), "query %q", k)
						} else {
							assert.Empty(t, r.URL.Query().Get(k), "query %q", k)
						}
					}

					return http.StatusOK, `{"timePeriod":{"year":2025,"month":3},"organization":"example","usageItems":[{"product":"actions","sku":"actions_linux","unitType":"minutes","pricePerUnit":0.008,"netQuantity":100,"netAmount":0.8}]}`
				})
				summary, err := tc.call(client, opts)
				require.NoError(t, err)
				require.NotNil(t, summary)
				assert.Equal(t, 2025, summary.TimePeriod.Year)
				require.NotNil(t, summary.TimePeriod.Month)
				assert.Equal(t, 3, *summary.TimePeriod.Month)
				assert.Nil(t, summary.TimePeriod.Day)
				require.Len(t, summary.UsageItems, 1)
				assert.Equal(t, "actions_linux", summary.UsageItems[0].SKU)
				assert.InDelta(t, 0.8, summary.UsageItems[0].NetAmount, 1e-9)
			})

			t.Run("nil options sends no query", func(t *testing.T) {
				client := newStubClient(t, func(r *http.Request) (int, string) {
					assert.Empty(t, r.URL.RawQuery)
					return http.StatusOK, `{"timePeriod":{"year":2025},"usageItems":[]}`
				})
				summary, err := tc.call(client, nil)
				require.NoError(t, err)
				require.NotNil(t, summary)
			})

			t.Run("api error", func(t *testing.T) {
				client := newStubClient(t, func(r *http.Request) (int, string) {
					return http.StatusNotFound, `{"message":"not found"}`
				})
				summary, err := tc.call(client, opts)
				require.Error(t, err)
				assert.Nil(t, summary)
				assert.IsType(t, &github.ErrorResponse{}, err)
			})
		})
	}
}

func TestGetAICreditUsage(t *testing.T) {
	orgOpts := &AICreditUsageOptions{
		Year: github.Ptr(2031), Month: github.Ptr(2), Day: github.Ptr(9),
		User: github.Ptr("fixture-user"), Model: github.Ptr("fixture-model"), Product: github.Ptr("fixture-product"),
	}
	userOpts := &AICreditUsageOptions{
		Year: github.Ptr(2031), Month: github.Ptr(2), Day: github.Ptr(9),
		Model: github.Ptr("fixture-model"), Product: github.Ptr("fixture-product"),
	}
	enterpriseOpts := &EnterpriseAICreditUsageOptions{
		EnterpriseUsageReportOptions: github.EnterpriseUsageReportOptions{
			Year: 2031, Month: 2, Day: 9, CostCenterID: "11111111-2222-4333-8444-555555555555",
		},
		Organization: "fixture-org",
		User:         "fixture-user",
		Model:        "fixture-model",
		Product:      "fixture-product",
	}
	tests := []struct {
		name     string
		path     string
		identity string
		query    url.Values
		call     func(*GitHubClient, bool) (*AICreditUsageReport, error)
	}{
		{
			name:     "organization",
			path:     "/organizations/fixture-org/settings/billing/ai_credit/usage",
			identity: `"organization":"fixture-org",`,
			query: url.Values{
				"year": {"2031"}, "month": {"2"}, "day": {"9"}, "user": {"fixture-user"},
				"model": {"fixture-model"}, "product": {"fixture-product"},
			},
			call: func(g *GitHubClient, withOptions bool) (*AICreditUsageReport, error) {
				var opts *AICreditUsageOptions
				if withOptions {
					opts = orgOpts
				}
				return g.GetOrgAICreditUsage(t.Context(), "fixture-org", opts)
			},
		},
		{
			name:     "user",
			path:     "/users/fixture-user/settings/billing/ai_credit/usage",
			identity: `"user":"fixture-user",`,
			query: url.Values{
				"year": {"2031"}, "month": {"2"}, "day": {"9"},
				"model": {"fixture-model"}, "product": {"fixture-product"},
			},
			call: func(g *GitHubClient, withOptions bool) (*AICreditUsageReport, error) {
				var opts *AICreditUsageOptions
				if withOptions {
					opts = userOpts
				}
				return g.GetUserAICreditUsage(t.Context(), "fixture-user", opts)
			},
		},
		{
			name:     "enterprise",
			path:     "/enterprises/fixture-enterprise/settings/billing/ai_credit/usage",
			identity: `"enterprise":"fixture-enterprise","organization":"fixture-org","user":"fixture-user","costCenter":{"id":"11111111-2222-4333-8444-555555555555","name":"Fixture Cost Center"},`,
			query: url.Values{
				"year": {"2031"}, "month": {"2"}, "day": {"9"}, "cost_center_id": {"11111111-2222-4333-8444-555555555555"},
				"organization": {"fixture-org"}, "user": {"fixture-user"},
				"model": {"fixture-model"}, "product": {"fixture-product"},
			},
			call: func(g *GitHubClient, withOptions bool) (*AICreditUsageReport, error) {
				var opts *EnterpriseAICreditUsageOptions
				if withOptions {
					opts = enterpriseOpts
				}
				return g.GetEnterpriseAICreditUsage(t.Context(), "fixture-enterprise", opts)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, withOptions := range []bool{false, true} {
				t.Run(fmt.Sprintf("options=%v", withOptions), func(t *testing.T) {
					g := newStubClient(t, func(r *http.Request) (int, string) {
						assert.Equal(t, http.MethodGet, r.Method)
						assert.Equal(t, tt.path, r.URL.Path)
						if withOptions {
							assert.Equal(t, tt.query, r.URL.Query())
						} else {
							assert.Empty(t, r.URL.RawQuery)
						}
						return http.StatusOK, `{` + tt.identity + `"timePeriod":{"year":2031,"month":2},"product":"fixture-product","model":"fixture-model","usageItems":[{"product":"fixture-product","model":"fixture-model","unitType":"ai-credits","grossQuantity":12.75,"netAmount":0.04,"tokenInput":1000,"tokenOutput":0,"tokenImageInput":3,"tokenImageOutput":4,"tokenCacheRead":5,"tokenCacheWrite":6},{"product":"fixture-product"}]}`
					})
					report, err := tt.call(g, withOptions)
					require.NoError(t, err)
					require.NotNil(t, report)
					assert.Equal(t, 2031, report.TimePeriod.Year)
					require.NotNil(t, report.TimePeriod.Month)
					assert.Equal(t, 2, *report.TimePeriod.Month)
					require.NotNil(t, report.Product)
					assert.Equal(t, "fixture-product", *report.Product)
					require.NotNil(t, report.Model)
					assert.Equal(t, "fixture-model", *report.Model)
					switch tt.name {
					case "organization":
						require.NotNil(t, report.Organization)
						assert.Equal(t, "fixture-org", *report.Organization)
						assert.Nil(t, report.Enterprise)
					case "user":
						require.NotNil(t, report.User)
						assert.Equal(t, "fixture-user", *report.User)
						assert.Nil(t, report.Organization)
					case "enterprise":
						require.NotNil(t, report.Enterprise)
						assert.Equal(t, "fixture-enterprise", *report.Enterprise)
						require.NotNil(t, report.CostCenter)
						assert.Equal(t, "11111111-2222-4333-8444-555555555555", report.CostCenter.ID)
					}
					require.Len(t, report.UsageItems, 2)
					item := report.UsageItems[0]
					require.NotNil(t, item)
					assert.InDelta(t, 12.75, item.GrossQuantity, 1e-9)
					assert.InDelta(t, 0.04, item.NetAmount, 1e-9)
					for _, token := range []struct {
						name  string
						value *int64
						want  int64
					}{
						{"input", item.TokenInput, 1000},
						{"output", item.TokenOutput, 0},
						{"image input", item.TokenImageInput, 3},
						{"image output", item.TokenImageOutput, 4},
						{"cache read", item.TokenCacheRead, 5},
						{"cache write", item.TokenCacheWrite, 6},
					} {
						require.NotNil(t, token.value, token.name)
						assert.Equal(t, token.want, *token.value, token.name)
					}
					require.NotNil(t, report.UsageItems[1])
					assert.Nil(t, report.UsageItems[1].TokenInput)
					assert.Nil(t, report.UsageItems[1].TokenOutput)
					assert.Nil(t, report.UsageItems[1].TokenImageInput)
					assert.Nil(t, report.UsageItems[1].TokenImageOutput)
					assert.Nil(t, report.UsageItems[1].TokenCacheRead)
					assert.Nil(t, report.UsageItems[1].TokenCacheWrite)
				})
			}

			t.Run("api error", func(t *testing.T) {
				g := newStubClient(t, func(*http.Request) (int, string) {
					return http.StatusForbidden, `{"message":"forbidden"}`
				})
				result, err := tt.call(g, true)
				require.Error(t, err)
				assert.IsType(t, &github.ErrorResponse{}, err)
				assert.Nil(t, result)
			})

			t.Run("invalid response", func(t *testing.T) {
				g := newStubClient(t, func(*http.Request) (int, string) {
					return http.StatusOK, `{"usageItems":[{"tokenInput":"invalid"}]}`
				})
				result, err := tt.call(g, true)
				require.Error(t, err)
				assert.Nil(t, result)
			})
		})
	}
}

func TestListBillingBudgets(t *testing.T) {
	opts := &BillingBudgetOptions{
		Scope: "user", User: "fixture-user",
		ListOptions: github.ListOptions{Page: 2, PerPage: 3},
	}
	tests := []struct {
		name string
		path string
		call func(*GitHubClient, *BillingBudgetOptions) (*BillingBudgets, error)
	}{
		{
			name: "organization",
			path: "/organizations/fixture-org/settings/billing/budgets",
			call: func(g *GitHubClient, opts *BillingBudgetOptions) (*BillingBudgets, error) {
				return g.ListOrgBillingBudgets(t.Context(), "fixture-org", opts)
			},
		},
		{
			name: "enterprise",
			path: "/enterprises/fixture-enterprise/settings/billing/budgets",
			call: func(g *GitHubClient, opts *BillingBudgetOptions) (*BillingBudgets, error) {
				return g.ListEnterpriseBillingBudgets(t.Context(), "fixture-enterprise", opts)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Run("page with effective budget", func(t *testing.T) {
				g := newStubClient(t, func(r *http.Request) (int, string) {
					assert.Equal(t, http.MethodGet, r.Method)
					assert.Equal(t, tt.path, r.URL.Path)
					assert.Equal(t, url.Values{
						"scope": {"user"}, "user": {"fixture-user"}, "page": {"2"}, "per_page": {"3"},
					}, r.URL.Query())
					return http.StatusOK, `{
											"budgets":[
												{"id":"fixture-budget","budget_type":"BundlePricing","budget_product_sku":"ai_credits","budget_scope":"user","user":"fixture-user","budget_amount":30,"consumed_amount":4.25,"prevent_further_usage":true,"expires_at":"2031-02-28","budget_alerting":{"will_alert":false,"alert_recipients":[]}},
												{"id":"fixture-zero","budget_scope":"multi_user_customer","budget_amount":0,"consumed_amount":0,"expires_at":null},
												{"id":"fixture-unknown"}
											],
											"user":"fixture-user",
											"effective_budget":{"id":"fixture-budget","budget_amount":30,"consumed_amount":4.25},
											"has_next_page":true,
											"total_count":8
										}`
				})
				result, err := tt.call(g, opts)
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Len(t, result.Budgets, 3)
				budget := result.Budgets[0]
				require.NotNil(t, budget)
				assert.Equal(t, "fixture-budget", budget.GetID())
				assert.Equal(t, "BundlePricing", budget.GetBudgetType())
				assert.Equal(t, "ai_credits", budget.GetBudgetProductSKU())
				assert.Equal(t, "user", budget.GetBudgetScope())
				assert.Equal(t, 30, budget.GetBudgetAmount())
				assert.True(t, budget.GetPreventFurtherUsage())
				require.NotNil(t, budget.User)
				assert.Equal(t, "fixture-user", *budget.User)
				require.NotNil(t, budget.ConsumedAmount)
				assert.InDelta(t, 4.25, *budget.ConsumedAmount, 1e-9)
				require.NotNil(t, budget.ExpiresAt)
				assert.Equal(t, "2031-02-28", *budget.ExpiresAt)
				require.NotNil(t, budget.BudgetAlerting)
				assert.False(t, budget.BudgetAlerting.GetWillAlert())
				assert.Equal(t, "multi_user_customer", result.Budgets[1].GetBudgetScope())
				require.NotNil(t, result.Budgets[1].ConsumedAmount)
				assert.Zero(t, *result.Budgets[1].ConsumedAmount)
				assert.Nil(t, result.Budgets[1].ExpiresAt)
				assert.Nil(t, result.Budgets[2].ConsumedAmount)
				assert.Nil(t, result.Budgets[2].ExpiresAt)
				require.NotNil(t, result.User)
				assert.Equal(t, "fixture-user", *result.User)
				require.NotNil(t, result.EffectiveBudget)
				assert.Equal(t, BillingEffectiveBudget{ID: "fixture-budget", BudgetAmount: 30, ConsumedAmount: 4.25}, *result.EffectiveBudget)
				require.NotNil(t, result.HasNextPage)
				assert.True(t, *result.HasNextPage)
				require.NotNil(t, result.TotalCount)
				assert.Equal(t, 8, *result.TotalCount)
			})

			t.Run("nil options and omitted metadata", func(t *testing.T) {
				g := newStubClient(t, func(r *http.Request) (int, string) {
					assert.Empty(t, r.URL.RawQuery)
					return http.StatusOK, `{"budgets":[]}`
				})
				result, err := tt.call(g, nil)
				require.NoError(t, err)
				require.NotNil(t, result)
				assert.Empty(t, result.Budgets)
				assert.Nil(t, result.EffectiveBudget)
				assert.Nil(t, result.HasNextPage)
				assert.Nil(t, result.TotalCount)
			})

			t.Run("last page", func(t *testing.T) {
				g := newStubClient(t, func(*http.Request) (int, string) {
					return http.StatusOK, `{"budgets":[],"has_next_page":false}`
				})
				result, err := tt.call(g, opts)
				require.NoError(t, err)
				require.NotNil(t, result)
				require.NotNil(t, result.HasNextPage)
				assert.False(t, *result.HasNextPage)
			})

			t.Run("api error", func(t *testing.T) {
				g := newStubClient(t, func(*http.Request) (int, string) {
					return http.StatusForbidden, `{"message":"forbidden"}`
				})
				result, err := tt.call(g, opts)
				require.Error(t, err)
				assert.IsType(t, &github.ErrorResponse{}, err)
				assert.Nil(t, result)
			})

			t.Run("invalid response", func(t *testing.T) {
				g := newStubClient(t, func(*http.Request) (int, string) {
					return http.StatusOK, `{"budgets":[{"budget_amount":"invalid"}]}`
				})
				result, err := tt.call(g, opts)
				require.Error(t, err)
				assert.Nil(t, result)
			})

			t.Run("effective budget missing amount", func(t *testing.T) {
				for _, body := range []string{
					`{"budgets":[],"effective_budget":{"id":"fixture-budget"}}`,
					`{"budgets":[],"effective_budget":{"id":"fixture-budget","budget_amount":null}}`,
				} {
					g := newStubClient(t, func(*http.Request) (int, string) { return http.StatusOK, body })
					result, err := tt.call(g, opts)
					require.ErrorContains(t, err, "did not contain budget_amount")
					assert.Nil(t, result)
				}
			})
		})
	}
}
