package gh

import (
	"context"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

type PushRuleBypassRequest = client.PushRuleBypassRequest

// BypassRequestTimePeriodList is the list of valid time period values for filtering bypass requests.
var BypassRequestTimePeriodList = []string{
	"hour",
	"day",
	"week",
	"month",
}

// BypassRequestStatusList is the list of valid status values for filtering bypass requests.
var BypassRequestStatusList = []string{
	"completed",
	"cancelled",
	"approved",
	"expired",
	"deleted",
	"denied",
	"open",
	"all",
}

// ListPushRuleBypassRequestsOptions holds filters for listing push rule bypass requests.
// RepositoryName is only applied to organization listings and OrganizationName only to enterprise listings.
type ListPushRuleBypassRequestsOptions struct {
	RepositoryName   string
	OrganizationName string
	Reviewer         string
	Requester        string
	TimePeriod       string
	RequestStatus    string
}

func (opts *ListPushRuleBypassRequestsOptions) ToGitHubOptions() *client.ListPushRuleBypassRequestsOptions {
	if opts == nil {
		return &client.ListPushRuleBypassRequestsOptions{}
	}
	return &client.ListPushRuleBypassRequestsOptions{
		RepositoryName:   opts.RepositoryName,
		OrganizationName: opts.OrganizationName,
		Reviewer:         opts.Reviewer,
		Requester:        opts.Requester,
		TimePeriod:       opts.TimePeriod,
		RequestStatus:    opts.RequestStatus,
	}
}

// ListRepositoryPushRuleBypassRequests lists push rule bypass requests for a repository.
func ListRepositoryPushRuleBypassRequests(ctx context.Context, g *GitHubClient, repo repository.Repository, options *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error) {
	opts := options.ToGitHubOptions()
	opts.RepositoryName = ""
	opts.OrganizationName = ""
	return g.ListRepositoryPushRuleBypassRequests(ctx, repo.Owner, repo.Name, opts)
}

// GetRepositoryPushRuleBypassRequest gets a push rule bypass request for a repository by its number.
func GetRepositoryPushRuleBypassRequest(ctx context.Context, g *GitHubClient, repo repository.Repository, number int64) (*PushRuleBypassRequest, error) {
	return g.GetRepositoryPushRuleBypassRequest(ctx, repo.Owner, repo.Name, number)
}

// ListOrgPushRuleBypassRequests lists push rule bypass requests within the organization repo.Owner.
func ListOrgPushRuleBypassRequests(ctx context.Context, g *GitHubClient, repo repository.Repository, options *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error) {
	opts := options.ToGitHubOptions()
	opts.OrganizationName = ""
	return g.ListOrgPushRuleBypassRequests(ctx, repo.Owner, opts)
}

// ListEnterprisePushRuleBypassRequests lists push rule bypass requests within the enterprise whose slug is enterprise.Owner.
func ListEnterprisePushRuleBypassRequests(ctx context.Context, g *GitHubClient, enterprise repository.Repository, options *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error) {
	opts := options.ToGitHubOptions()
	opts.RepositoryName = ""
	return g.ListEnterprisePushRuleBypassRequests(ctx, enterprise.Owner, opts)
}
