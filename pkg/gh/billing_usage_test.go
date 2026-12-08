package gh

import (
	"testing"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/google/go-github/v93/github"
)

func sampleBillingRows() []BillingUsageRow {
	return []BillingUsageRow{
		{Date: "2026-01-01", Product: "actions", SKU: "actions_linux", Quantity: 10, UnitType: "minutes", GrossAmount: 0.08, DiscountAmount: 0.08, Organization: "example-org", Repository: "example-org/repo-a"},
		{Date: "2026-01-02", Product: "actions", SKU: "actions_linux", Quantity: 5, UnitType: "minutes", GrossAmount: 0.04, NetAmount: 0.04, Organization: "example-org", Repository: "example-org/repo-b"},
		{Date: "2026-01-02", Product: "actions", SKU: "actions_storage", Quantity: 2, UnitType: "gigabyte-hours", GrossAmount: 0.01, NetAmount: 0.01, Organization: "example-org", Repository: "example-org/repo-b"},
		{Date: "2026-01-02", Product: "Copilot", SKU: "copilot_seat", Quantity: 1, UnitType: "user-months", GrossAmount: 19, NetAmount: 19, Organization: "example-org"},
	}
}

func TestParseBillingGroupBy(t *testing.T) {
	for _, value := range append(BillingGroupByValues(), "") {
		if _, err := ParseBillingGroupBy(value); err != nil {
			t.Errorf("ParseBillingGroupBy(%q) error: %v", value, err)
		}
	}
	if _, err := ParseBillingGroupBy("team"); err == nil {
		t.Error("ParseBillingGroupBy(team) succeeded")
	}
}

func TestFilterBillingUsageRows(t *testing.T) {
	for _, test := range []struct {
		name          string
		product, repo string
		want          int
	}{
		{"none", "", "", 4},
		{"product case insensitive", "ACTIONS", "", 3},
		{"repository full name", "", "example-org/repo-b", 2},
		{"repository and product", "copilot", "example-org/repo-b", 0},
		{"unknown", "packages", "", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := len(FilterBillingUsageRows(sampleBillingRows(), test.product, test.repo)); got != test.want {
				t.Errorf("got %d rows, want %d", got, test.want)
			}
		})
	}
}

func TestFilterBillingUsageRowsBareRepositoryName(t *testing.T) {
	rows := []BillingUsageRow{{Repository: "repo-a"}, {Repository: "repo-b"}}
	if got := FilterBillingUsageRows(rows, "", "example-org/repo-a"); len(got) != 1 || got[0].Repository != "repo-a" {
		t.Errorf("got %+v", got)
	}
}

func TestGroupBillingUsageRows(t *testing.T) {
	groups := GroupBillingUsageRows(sampleBillingRows(), BillingGroupBySKU)
	if len(groups) != 3 {
		t.Fatalf("got %d groups, want 3", len(groups))
	}
	linux := groups[0]
	if linux.Key != "actions_linux" || linux.Lines != 2 || linux.Quantity == nil || *linux.Quantity != 15 || linux.UnitType != "minutes" {
		t.Errorf("unexpected group %+v", linux)
	}
	if linux.GrossAmount != 0.12 || linux.NetAmount != 0.04 {
		t.Errorf("unexpected amounts %+v", linux)
	}
}

func TestGroupBillingUsageRowsMixedUnit(t *testing.T) {
	groups := GroupBillingUsageRows(sampleBillingRows(), BillingGroupByDate)
	if len(groups) != 2 || groups[1].Key != "2026-01-02" || groups[1].UnitType != BillingMixedUnit || groups[1].Quantity != nil {
		t.Errorf("unexpected groups %+v", groups)
	}
}

func TestBillingUsageRowsFromReport(t *testing.T) {
	report := &github.UsageReport{UsageItems: []*github.UsageItem{
		nil,
		{Date: "2026-01-01", Product: "actions", SKU: "actions_linux", Quantity: 3, UnitType: "minutes", OrganizationName: github.Ptr("example-org"), RepositoryName: github.Ptr("example-org/repo-a")},
	}}
	rows := BillingUsageRowsFromReport(report)
	if len(rows) != 1 || rows[0].Organization != "example-org" || rows[0].Repository != "example-org/repo-a" {
		t.Errorf("unexpected rows %+v", rows)
	}
	if BillingUsageRowsFromReport(nil) != nil {
		t.Error("nil report must yield no rows")
	}
}

func TestBillingUsageRowsFromEnterpriseReport(t *testing.T) {
	report := &github.EnterpriseUsageReport{UsageItems: []*github.EnterpriseUsageItem{
		{Date: "2026-01-01", Product: "actions", SKU: "actions_linux", OrganizationName: "example-org"},
	}}
	rows := BillingUsageRowsFromEnterpriseReport(report)
	if len(rows) != 1 || rows[0].Organization != "example-org" || rows[0].Repository != "" {
		t.Errorf("unexpected rows %+v", rows)
	}
}

func TestFilterBillingUsageRowsBareRepositoryNameOtherOrganization(t *testing.T) {
	rows := []BillingUsageRow{{Organization: "org-a", Repository: "shared"}, {Organization: "org-b", Repository: "shared"}, {Repository: "shared"}}
	got := FilterBillingUsageRows(rows, "", "org-a/shared")
	if len(got) != 2 || got[0].Organization != "org-a" || got[1].Organization != "" {
		t.Fatalf("unexpected rows: %+v", got)
	}
}

func TestGroupBillingUsageRowsBareRepositoryNameOtherOrganization(t *testing.T) {
	rows := []BillingUsageRow{{Organization: "org-a", Repository: "shared"}, {Organization: "org-b", Repository: "shared"}, {Organization: "org-a", Repository: "org-a/shared"}}
	groups := GroupBillingUsageRows(rows, BillingGroupByRepository)
	if len(groups) != 2 || groups[0].Key != "org-a/shared" || groups[0].Lines != 2 || groups[1].Key != "org-b/shared" {
		t.Fatalf("unexpected groups: %+v", groups)
	}
}

func TestAICreditAndBudgetWrappersUseOwner(t *testing.T) {
	owner := repository.Repository{Owner: "fixture-owner", Name: "fixture-repository"}
	const usage = `{"timePeriod":{"year":2031},"usageItems":[]}`
	const budgets = `{"budgets":[]}`
	tests := []struct {
		name string
		path string
		body string
		call func(*GitHubClient) error
	}{
		{
			name: "organization usage", path: "organizations/fixture-owner/settings/billing/ai_credit/usage", body: usage,
			call: func(g *GitHubClient) error {
				_, err := GetOrgAICreditUsage(t.Context(), g, owner, nil)
				return err
			},
		},
		{
			name: "user usage", path: "users/fixture-owner/settings/billing/ai_credit/usage", body: usage,
			call: func(g *GitHubClient) error {
				_, err := GetUserAICreditUsage(t.Context(), g, owner, nil)
				return err
			},
		},
		{
			name: "enterprise usage", path: "enterprises/fixture-owner/settings/billing/ai_credit/usage", body: usage,
			call: func(g *GitHubClient) error {
				_, err := GetEnterpriseAICreditUsage(t.Context(), g, owner, nil)
				return err
			},
		},
		{
			name: "organization budgets", path: "organizations/fixture-owner/settings/billing/budgets", body: budgets,
			call: func(g *GitHubClient) error {
				_, err := ListOrgBillingBudgets(t.Context(), g, owner, nil)
				return err
			},
		},
		{
			name: "enterprise budgets", path: "enterprises/fixture-owner/settings/billing/budgets", body: budgets,
			call: func(g *GitHubClient) error {
				_, err := ListEnterpriseBillingBudgets(t.Context(), g, owner, nil)
				return err
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, _ := newFixtureClient(t, map[string]fixtureResponse{"GET " + fixtureAPI + tt.path: ok(tt.body)})
			if err := tt.call(g); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestListAllBillingBudgetsFollowsPages(t *testing.T) {
	owner := repository.Repository{Owner: "fixture-owner"}
	for _, tt := range []struct {
		name string
		base string
		call func(*GitHubClient, *BillingBudgetOptions) (*BillingBudgets, error)
	}{
		{"organization", "organizations/fixture-owner/settings/billing/budgets", func(g *GitHubClient, o *BillingBudgetOptions) (*BillingBudgets, error) {
			return ListAllOrgBillingBudgets(t.Context(), g, owner, o)
		}},
		{"enterprise", "enterprises/fixture-owner/settings/billing/budgets", func(g *GitHubClient, o *BillingBudgetOptions) (*BillingBudgets, error) {
			return ListAllEnterpriseBillingBudgets(t.Context(), g, owner, o)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g, tr := newFixtureClient(t, map[string]fixtureResponse{
				"GET " + fixtureAPI + tt.base + "?page=1&scope=user": ok(`{"budgets":[{"id":"b1"}],"user":"fixture-user","effective_budget":{"id":"b1","budget_amount":5,"consumed_amount":1.5},"has_next_page":true,"total_count":2}`),
				"GET " + fixtureAPI + tt.base + "?page=2&scope=user": ok(`{"budgets":[{"id":"b2"}],"has_next_page":false,"total_count":2}`),
			})
			opts := &BillingBudgetOptions{Scope: "user"}
			got, err := tt.call(g, opts)
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Budgets) != 2 || got.Budgets[0].GetID() != "b1" || got.Budgets[1].GetID() != "b2" {
				t.Fatalf("budgets = %+v", got.Budgets)
			}
			if got.User == nil || *got.User != "fixture-user" || got.EffectiveBudget == nil || got.EffectiveBudget.ConsumedAmount != 1.5 {
				t.Errorf("first page metadata lost: %+v", got)
			}
			if got.TotalCount == nil || *got.TotalCount != 2 || got.HasNextPage == nil || *got.HasNextPage {
				t.Errorf("page metadata = total %v next %v", got.TotalCount, got.HasNextPage)
			}
			if opts.Page != 0 {
				t.Errorf("caller options mutated: page %d", opts.Page)
			}
			if len(tr.requests) != 2 {
				t.Errorf("got %d requests, want 2", len(tr.requests))
			}
		})
	}
}

func TestListAllBillingBudgetsReturnsPageError(t *testing.T) {
	g, _ := newFixtureClient(t, map[string]fixtureResponse{
		"GET " + fixtureAPI + "organizations/fixture-owner/settings/billing/budgets?page=1": ok(`{"budgets":[{"id":"b1"}],"has_next_page":true}`),
	})
	if _, err := ListAllOrgBillingBudgets(t.Context(), g, repository.Repository{Owner: "fixture-owner"}, nil); err == nil {
		t.Fatal("expected error from missing second page")
	}
}
