package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/google/go-github/v93/github"
)

// ListRepositoryBranchRules retrieves every page of raw rules for a branch.
func (g *GitHubClient) ListRepositoryBranchRules(ctx context.Context, owner, repo, branch string) ([]*json.RawMessage, error) {
	path := fmt.Sprintf("repos/%s/%s/rules/branches/%s", url.PathEscape(owner), url.PathEscape(repo), url.PathEscape(branch))
	opts := &github.ListOptions{Page: 1}
	seen := make(map[int]bool)
	return paginate(ctx, opts, 0, func(ctx context.Context) ([]*json.RawMessage, *github.Response, error) {
		if seen[opts.Page] {
			return nil, nil, fmt.Errorf("repeated branch rules page %d", opts.Page)
		}
		seen[opts.Page] = true
		u, err := addOptions(path, opts)
		if err != nil {
			return nil, nil, err
		}
		req, err := g.client.NewRequest(ctx, "GET", u, nil)
		if err != nil {
			return nil, nil, err
		}
		var rules []*json.RawMessage
		resp, err := g.client.Do(req, &rules)
		if err != nil {
			return nil, resp, err
		}
		if rules == nil {
			return nil, resp, fmt.Errorf("invalid branch rules response")
		}
		return rules, resp, nil
	})
}

// GetRepositoryRulesetRaw retrieves a ruleset without discarding unknown fields.
func (g *GitHubClient) GetRepositoryRulesetRaw(ctx context.Context, owner, repo string, rulesetID int64, includesParents bool) (json.RawMessage, error) {
	path := fmt.Sprintf("repos/%s/%s/rulesets/%d?includes_parents=%t", url.PathEscape(owner), url.PathEscape(repo), rulesetID, includesParents)
	req, err := g.client.NewRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var ruleset json.RawMessage
	_, err = g.client.Do(req, &ruleset)
	if err != nil {
		return nil, err
	}
	return ruleset, nil
}

// ListRepositoryRulesets retrieves all rulesets for a specific repository
func (g *GitHubClient) ListRepositoryRulesets(ctx context.Context, owner string, repo string, includesParents bool) ([]*github.RepositoryRuleset, error) {
	allRulesets := []*github.RepositoryRuleset{}
	opt := &github.RepositoryListRulesetsOptions{
		IncludesParents: github.Ptr(includesParents),
		ListOptions: github.ListOptions{
			PerPage: defaultPerPage,
		},
	}
	seen := map[int]bool{1: true}

	for {
		rulesets, resp, err := g.client.Repositories.GetAllRulesets(ctx, owner, repo, opt)
		if err != nil {
			return nil, err
		}
		if rulesets == nil {
			return nil, fmt.Errorf("invalid repository rulesets response")
		}
		allRulesets = append(allRulesets, rulesets...)
		if resp.NextPage == 0 {
			break
		}
		if resp.NextPage < 0 || seen[resp.NextPage] {
			return nil, fmt.Errorf("invalid or repeated repository rulesets page %d", resp.NextPage)
		}
		seen[resp.NextPage] = true
		opt.Page = resp.NextPage
	}

	return allRulesets, nil
}

// GetRepositoryRuleset retrieves a single ruleset for a specific repository by ruleset ID
func (g *GitHubClient) GetRepositoryRuleset(ctx context.Context, owner string, repo string, rulesetID int64, includesParents bool) (*github.RepositoryRuleset, error) {
	ruleset, _, err := g.client.Repositories.GetRuleset(ctx, owner, repo, rulesetID, includesParents)
	if err != nil {
		return nil, err
	}

	return ruleset, nil
}

// CreateRepositoryRuleset creates a new ruleset for a specific repository
func (g *GitHubClient) CreateRepositoryRuleset(ctx context.Context, owner string, repo string, ruleset *github.RepositoryRuleset) (*github.RepositoryRuleset, error) {
	createdRuleset, _, err := g.client.Repositories.CreateRuleset(ctx, owner, repo, *ruleset)
	if err != nil {
		return nil, err
	}

	return createdRuleset, nil
}

// UpdateRepositoryRuleset updates an existing ruleset for a specific repository
func (g *GitHubClient) UpdateRepositoryRuleset(ctx context.Context, owner string, repo string, rulesetID int64, ruleset *github.RepositoryRuleset) (*github.RepositoryRuleset, error) {
	updatedRuleset, _, err := g.client.Repositories.UpdateRuleset(ctx, owner, repo, rulesetID, *ruleset)
	if err != nil {
		return nil, err
	}

	return updatedRuleset, nil
}

// DeleteRepositoryRuleset deletes a single ruleset for a specific repository by ruleset ID
func (g *GitHubClient) DeleteRepositoryRuleset(ctx context.Context, owner string, repo string, rulesetID int64) error {
	_, err := g.client.Repositories.DeleteRuleset(ctx, owner, repo, rulesetID)
	if err != nil {
		return err
	}

	return nil
}

// ListOrgRulesets retrieves all rulesets for a specific organization
func (g *GitHubClient) ListOrgRulesets(ctx context.Context, org string) ([]*github.RepositoryRuleset, error) {
	allRulesets := []*github.RepositoryRuleset{}
	opt := &github.ListOptions{
		PerPage: defaultPerPage,
	}

	for {
		rulesets, resp, err := g.client.Organizations.ListAllRepositoryRulesets(ctx, org, opt)
		if err != nil {
			return nil, err
		}
		allRulesets = append(allRulesets, rulesets...)
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	return allRulesets, nil
}

// GetOrgRuleset retrieves a single ruleset for a specific organization by ruleset ID
func (g *GitHubClient) GetOrgRuleset(ctx context.Context, org string, rulesetID int64) (*github.RepositoryRuleset, error) {
	ruleset, _, err := g.client.Organizations.GetRepositoryRuleset(ctx, org, rulesetID)
	if err != nil {
		return nil, err
	}

	return ruleset, nil
}

// CreateOrgRuleset creates a new ruleset for a specific organization
func (g *GitHubClient) CreateOrgRuleset(ctx context.Context, org string, ruleset *github.RepositoryRuleset) (*github.RepositoryRuleset, error) {
	createdRuleset, _, err := g.client.Organizations.CreateRepositoryRuleset(ctx, org, *ruleset)
	if err != nil {
		return nil, err
	}

	return createdRuleset, nil
}

// UpdateOrgRuleset updates an existing ruleset for a specific organization
func (g *GitHubClient) UpdateOrgRuleset(ctx context.Context, org string, rulesetID int64, ruleset *github.RepositoryRuleset) (*github.RepositoryRuleset, error) {
	updatedRuleset, _, err := g.client.Organizations.UpdateRepositoryRuleset(ctx, org, rulesetID, *ruleset)
	if err != nil {
		return nil, err
	}

	return updatedRuleset, nil
}

// DeleteOrgRuleset deletes a single ruleset for a specific organization by ruleset ID
func (g *GitHubClient) DeleteOrgRuleset(ctx context.Context, org string, rulesetID int64) error {
	_, err := g.client.Organizations.DeleteRepositoryRuleset(ctx, org, rulesetID)
	if err != nil {
		return err
	}

	return nil
}
