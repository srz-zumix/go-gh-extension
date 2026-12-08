package gh

import (
	"context"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/google/go-github/v93/github"
	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

// BillingUsageOptions selects the period of a billing usage report.
type BillingUsageOptions = client.BillingUsageOptions

// BillingUsageSummaryOptions selects the period and filters of a billing usage summary.
type BillingUsageSummaryOptions = client.BillingUsageSummaryOptions

// BillingUsageSummaryItem is a usage line of a billing usage summary.
type BillingUsageSummaryItem = client.BillingUsageSummaryItem

// BillingUsageSummary is the billing usage summary of an organization, user or enterprise.
type BillingUsageSummary = client.BillingUsageSummary

// AICreditUsageOptions filters organization or personal AI credit usage.
// The User filter is supported by the organization endpoint only.
type AICreditUsageOptions = client.AICreditUsageOptions

// EnterpriseAICreditUsageOptions filters enterprise AI credit usage.
type EnterpriseAICreditUsageOptions = client.EnterpriseAICreditUsageOptions

// AICreditUsageItem is an AI credit usage line with optional token details.
type AICreditUsageItem = client.AICreditUsageItem

// AICreditUsageReport is the AI credit usage of an organization, user or enterprise.
type AICreditUsageReport = client.AICreditUsageReport

// BillingBudgetOptions selects a page and filters of organization or enterprise budgets.
type BillingBudgetOptions = client.BillingBudgetOptions

// BillingBudget is a configured billing budget. Amounts are in USD.
// For AI credits, check BudgetProductSKU for "ai_credits" and PreventFurtherUsage for enforcement.
type BillingBudget = client.BillingBudget

// BillingEffectiveBudget is the effective budget returned for a user, in USD.
type BillingEffectiveBudget = client.BillingEffectiveBudget

// BillingBudgets is one page of configured budgets, not the included AI credit allowance.
type BillingBudgets = client.BillingBudgets

// GetOrgUsageReport gets the billing usage report of the organization that owns repo (wrapper).
func GetOrgUsageReport(ctx context.Context, g *GitHubClient, repo repository.Repository, opts *BillingUsageOptions) (*github.UsageReport, error) {
	return g.GetOrgUsageReport(ctx, repo.Owner, opts)
}

// GetUserUsageReport gets the billing usage report of the user that owns repo (wrapper).
func GetUserUsageReport(ctx context.Context, g *GitHubClient, repo repository.Repository, opts *BillingUsageOptions) (*github.UsageReport, error) {
	return g.GetUserUsageReport(ctx, repo.Owner, opts)
}

// GetEnterpriseUsageReport gets the billing usage report of an enterprise whose slug is enterprise.Owner (wrapper).
func GetEnterpriseUsageReport(ctx context.Context, g *GitHubClient, enterprise repository.Repository, opts *BillingUsageOptions) (*github.EnterpriseUsageReport, error) {
	return g.GetEnterpriseUsageReport(ctx, enterprise.Owner, opts)
}

// GetOrgUsageSummary gets the billing usage summary of the organization that owns repo (wrapper).
func GetOrgUsageSummary(ctx context.Context, g *GitHubClient, repo repository.Repository, opts *BillingUsageSummaryOptions) (*BillingUsageSummary, error) {
	return g.GetOrgUsageSummary(ctx, repo.Owner, opts)
}

// GetUserUsageSummary gets the billing usage summary of the user that owns repo (wrapper).
func GetUserUsageSummary(ctx context.Context, g *GitHubClient, repo repository.Repository, opts *BillingUsageSummaryOptions) (*BillingUsageSummary, error) {
	return g.GetUserUsageSummary(ctx, repo.Owner, opts)
}

// GetEnterpriseUsageSummary gets the billing usage summary of an enterprise whose slug is enterprise.Owner (wrapper).
func GetEnterpriseUsageSummary(ctx context.Context, g *GitHubClient, enterprise repository.Repository, opts *BillingUsageSummaryOptions) (*BillingUsageSummary, error) {
	return g.GetEnterpriseUsageSummary(ctx, enterprise.Owner, opts)
}

// GetOrgAICreditUsage gets AI credit usage billed to the organization that owns repo.
func GetOrgAICreditUsage(ctx context.Context, g *GitHubClient, repo repository.Repository, opts *AICreditUsageOptions) (*AICreditUsageReport, error) {
	return g.GetOrgAICreditUsage(ctx, repo.Owner, opts)
}

// GetUserAICreditUsage gets AI credit usage billed directly to the user that owns repo.
func GetUserAICreditUsage(ctx context.Context, g *GitHubClient, repo repository.Repository, opts *AICreditUsageOptions) (*AICreditUsageReport, error) {
	return g.GetUserAICreditUsage(ctx, repo.Owner, opts)
}

// GetEnterpriseAICreditUsage gets AI credit usage billed to the enterprise whose slug is enterprise.Owner.
func GetEnterpriseAICreditUsage(ctx context.Context, g *GitHubClient, enterprise repository.Repository, opts *EnterpriseAICreditUsageOptions) (*AICreditUsageReport, error) {
	return g.GetEnterpriseAICreditUsage(ctx, enterprise.Owner, opts)
}

// ListOrgBillingBudgets gets one page of configured budgets for the organization that owns repo.
// Inspect HasNextPage and set opts.Page to retrieve later pages.
func ListOrgBillingBudgets(ctx context.Context, g *GitHubClient, repo repository.Repository, opts *BillingBudgetOptions) (*BillingBudgets, error) {
	return g.ListOrgBillingBudgets(ctx, repo.Owner, opts)
}

// ListEnterpriseBillingBudgets gets one page of configured budgets for the enterprise whose slug is enterprise.Owner.
// Inspect HasNextPage and set opts.Page to retrieve later pages.
func ListEnterpriseBillingBudgets(ctx context.Context, g *GitHubClient, enterprise repository.Repository, opts *BillingBudgetOptions) (*BillingBudgets, error) {
	return g.ListEnterpriseBillingBudgets(ctx, enterprise.Owner, opts)
}

// ListAllOrgBillingBudgets gets every page of configured budgets for the organization that owns repo.
// opts.Page is used as the first page; the remaining filters are applied to every page.
func ListAllOrgBillingBudgets(ctx context.Context, g *GitHubClient, repo repository.Repository, opts *BillingBudgetOptions) (*BillingBudgets, error) {
	return listAllBillingBudgets(opts, func(o *BillingBudgetOptions) (*BillingBudgets, error) {
		return g.ListOrgBillingBudgets(ctx, repo.Owner, o)
	})
}

// ListAllEnterpriseBillingBudgets gets every page of configured budgets for the enterprise whose slug is enterprise.Owner.
// opts.Page is used as the first page; the remaining filters are applied to every page.
func ListAllEnterpriseBillingBudgets(ctx context.Context, g *GitHubClient, enterprise repository.Repository, opts *BillingBudgetOptions) (*BillingBudgets, error) {
	return listAllBillingBudgets(opts, func(o *BillingBudgetOptions) (*BillingBudgets, error) {
		return g.ListEnterpriseBillingBudgets(ctx, enterprise.Owner, o)
	})
}

// listAllBillingBudgets follows has_next_page and merges the budgets of every page.
// The user, effective budget and total count are taken from the first page.
func listAllBillingBudgets(opts *BillingBudgetOptions, list func(*BillingBudgetOptions) (*BillingBudgets, error)) (*BillingBudgets, error) {
	pageOpts := BillingBudgetOptions{}
	if opts != nil {
		pageOpts = *opts
	}
	if pageOpts.Page < 1 {
		pageOpts.Page = 1
	}
	var all *BillingBudgets
	for {
		page, err := list(&pageOpts)
		if err != nil {
			return nil, err
		}
		if all == nil {
			all = &BillingBudgets{User: page.User, EffectiveBudget: page.EffectiveBudget, TotalCount: page.TotalCount}
		}
		all.Budgets = append(all.Budgets, page.Budgets...)
		if page.HasNextPage == nil || !*page.HasNextPage || len(page.Budgets) == 0 {
			break
		}
		pageOpts.Page++
	}
	hasNext := false
	all.HasNextPage = &hasNext
	return all, nil
}
