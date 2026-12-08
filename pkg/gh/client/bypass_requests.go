package client

import (
	"context"
	"fmt"
	"net/url"

	"github.com/google/go-github/v93/github"
)

const bypassRequestsAPIVersion = "2026-03-10"

// PushRuleBypassRequest represents a request to bypass push rules.
// Note: This is not yet part of the official go-github library.
type PushRuleBypassRequest struct {
	ID                 *int64                       `json:"id,omitempty"`
	Number             *int64                       `json:"number,omitempty"`
	Repository         *BypassRequestRepository     `json:"repository,omitempty"`
	Organization       *BypassRequestOrganization   `json:"organization,omitempty"`
	Requester          *BypassRequestActor          `json:"requester,omitempty"`
	RequestType        *string                      `json:"request_type,omitempty"`
	Data               []*PushRuleBypassRequestData `json:"data,omitempty"`
	ResourceIdentifier *string                      `json:"resource_identifier,omitempty"`
	Status             *string                      `json:"status,omitempty"`
	RequesterComment   *string                      `json:"requester_comment,omitempty"`
	ExpiresAt          *github.Timestamp            `json:"expires_at,omitempty"`
	CreatedAt          *github.Timestamp            `json:"created_at,omitempty"`
	Responses          []*BypassResponse            `json:"responses,omitempty"`
	URL                *string                      `json:"url,omitempty"`
	HTMLURL            *string                      `json:"html_url,omitempty"`
}

// BypassRequestRepository represents the repository of a bypass request.
type BypassRequestRepository struct {
	ID       *int64  `json:"id,omitempty"`
	Name     *string `json:"name,omitempty"`
	FullName *string `json:"full_name,omitempty"`
}

// BypassRequestOrganization represents the organization of a bypass request.
type BypassRequestOrganization struct {
	ID   *int64  `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

// BypassRequestActor represents the requester or reviewer of a bypass request.
type BypassRequestActor struct {
	ActorID   *int64  `json:"actor_id,omitempty"`
	ActorName *string `json:"actor_name,omitempty"`
}

// PushRuleBypassRequestData describes a push rule that is requested to be bypassed.
type PushRuleBypassRequestData struct {
	RulesetID       *int64  `json:"ruleset_id,omitempty"`
	RulesetName     *string `json:"ruleset_name,omitempty"`
	TotalViolations *int    `json:"total_violations,omitempty"`
	RuleType        *string `json:"rule_type,omitempty"`
}

// BypassResponse represents a reviewer response to a bypass request.
type BypassResponse struct {
	ID        *int64              `json:"id,omitempty"`
	Reviewer  *BypassRequestActor `json:"reviewer,omitempty"`
	Status    *string             `json:"status,omitempty"`
	CreatedAt *github.Timestamp   `json:"created_at,omitempty"`
}

// ListPushRuleBypassRequestsOptions specifies the optional parameters for listing push rule bypass requests.
// RepositoryName is only used by the organization endpoint and OrganizationName only by the enterprise endpoint.
type ListPushRuleBypassRequestsOptions struct {
	RepositoryName   string `url:"repository_name,omitempty"`
	OrganizationName string `url:"organization_name,omitempty"`
	Reviewer         string `url:"reviewer,omitempty"`
	Requester        string `url:"requester,omitempty"`
	TimePeriod       string `url:"time_period,omitempty"`
	RequestStatus    string `url:"request_status,omitempty"`
	github.ListOptions
}

func (g *GitHubClient) listPushRuleBypassRequests(ctx context.Context, path string, opts *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error) {
	opt := ListPushRuleBypassRequestsOptions{}
	if opts != nil {
		opt = *opts
	}
	if opt.PerPage == 0 {
		opt.PerPage = defaultPerPage
	}

	all := []*PushRuleBypassRequest{}
	for {
		u, err := addOptions(path, &opt)
		if err != nil {
			return nil, err
		}

		req, err := g.client.NewRequest(ctx, "GET", u, nil, github.WithVersion(bypassRequestsAPIVersion))
		if err != nil {
			return nil, err
		}

		var requests []*PushRuleBypassRequest
		resp, err := g.client.Do(req, &requests)
		if err != nil {
			return nil, err
		}

		all = append(all, requests...)
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	return all, nil
}

// ListRepositoryPushRuleBypassRequests lists push rule bypass requests for a repository.
// https://docs.github.com/en/enterprise-cloud@latest/rest/repos/bypass-requests#list-repository-push-rule-bypass-requests
func (g *GitHubClient) ListRepositoryPushRuleBypassRequests(ctx context.Context, owner string, repo string, opts *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error) {
	return g.listPushRuleBypassRequests(ctx, fmt.Sprintf("repos/%s/%s/bypass-requests/push-rules", url.PathEscape(owner), url.PathEscape(repo)), opts)
}

// GetRepositoryPushRuleBypassRequest gets a push rule bypass request for a repository by its number.
// https://docs.github.com/en/enterprise-cloud@latest/rest/repos/bypass-requests#get-a-repository-push-bypass-request
func (g *GitHubClient) GetRepositoryPushRuleBypassRequest(ctx context.Context, owner string, repo string, number int64) (*PushRuleBypassRequest, error) {
	u := fmt.Sprintf("repos/%s/%s/bypass-requests/push-rules/%d", url.PathEscape(owner), url.PathEscape(repo), number)
	req, err := g.client.NewRequest(ctx, "GET", u, nil, github.WithVersion(bypassRequestsAPIVersion))
	if err != nil {
		return nil, err
	}

	var request *PushRuleBypassRequest
	if _, err := g.client.Do(req, &request); err != nil {
		return nil, err
	}
	return request, nil
}

// ListOrgPushRuleBypassRequests lists push rule bypass requests within an organization.
// https://docs.github.com/en/enterprise-cloud@latest/rest/orgs/bypass-requests#list-push-rule-bypass-requests-within-an-organization
func (g *GitHubClient) ListOrgPushRuleBypassRequests(ctx context.Context, org string, opts *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error) {
	return g.listPushRuleBypassRequests(ctx, fmt.Sprintf("orgs/%s/bypass-requests/push-rules", url.PathEscape(org)), opts)
}

// ListEnterprisePushRuleBypassRequests lists push rule bypass requests within an enterprise.
// https://docs.github.com/en/enterprise-cloud@latest/rest/enterprise-admin/bypass-requests#list-push-rule-bypass-requests-within-an-enterprise
func (g *GitHubClient) ListEnterprisePushRuleBypassRequests(ctx context.Context, enterprise string, opts *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error) {
	return g.listPushRuleBypassRequests(ctx, fmt.Sprintf("enterprises/%s/bypass-requests/push-rules", url.PathEscape(enterprise)), opts)
}
