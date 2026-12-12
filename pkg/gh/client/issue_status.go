package client

import (
	"context"
	"fmt"

	"github.com/google/go-github/v93/github"
	"github.com/shurcooL/githubv4"
)

// IssueStatusCategory describes how a planning status affects an issue's state.
type IssueStatusCategory struct {
	Key         string
	Name        string
	State       string
	StateReason *string
}

// IssueStatus is a repository-specific status that can be assigned to an issue.
type IssueStatus struct {
	ID       string
	Name     string
	Category IssueStatusCategory
}

// IssueWithStatus contains an issue and its native status.
type IssueWithStatus struct {
	Issue  *github.Issue
	Status *IssueStatus
}

type planningStatusGraphQL struct {
	ID       githubv4.ID
	Name     githubv4.String
	Category struct {
		Key         githubv4.String
		Name        githubv4.String
		State       githubv4.String
		StateReason *githubv4.String
	}
}

func (s *planningStatusGraphQL) toIssueStatus() *IssueStatus {
	if s == nil {
		return nil
	}
	status := &IssueStatus{
		ID:   fmt.Sprint(s.ID),
		Name: string(s.Name),
		Category: IssueStatusCategory{
			Key:   string(s.Category.Key),
			Name:  string(s.Category.Name),
			State: string(s.Category.State),
		},
	}
	if s.Category.StateReason != nil {
		stateReason := string(*s.Category.StateReason)
		status.Category.StateReason = &stateReason
	}
	return status
}

type issueWithStatusGraphQL struct {
	ID     githubv4.ID
	Number githubv4.Int
	Title  githubv4.String
	Body   githubv4.String
	Status *planningStatusGraphQL
}

func (i *issueWithStatusGraphQL) toIssueWithStatus() *IssueWithStatus {
	if i == nil {
		return nil
	}
	number := int(i.Number)
	title := string(i.Title)
	body := string(i.Body)
	return &IssueWithStatus{
		Issue: &github.Issue{
			NodeID: github.Ptr(fmt.Sprint(i.ID)),
			Number: github.Ptr(number),
			Title:  github.Ptr(title),
			Body:   github.Ptr(body),
		},
		Status: i.Status.toIssueStatus(),
	}
}

// ListRepositoryIssueStatuses returns all statuses configured for a repository.
func (g *GitHubClient) ListRepositoryIssueStatuses(ctx context.Context, owner, repo string) ([]*IssueStatus, error) {
	graphql, err := g.GetOrCreateGraphQLClient()
	if err != nil {
		return nil, err
	}

	var query struct {
		Repository *struct {
			PlanningStatuses struct {
				Nodes    []planningStatusGraphQL
				PageInfo struct {
					EndCursor   githubv4.String
					HasNextPage bool
				}
			} `graphql:"planningStatuses(first: 100, after: $cursor)"`
		} `graphql:"repository(owner: $owner, name: $repo)"`
	}
	variables := map[string]any{
		"owner":  githubv4.String(owner),
		"repo":   githubv4.String(repo),
		"cursor": (*githubv4.String)(nil),
	}

	statuses := []*IssueStatus{}
	for {
		if err := graphql.Query(ctx, &query, variables); err != nil {
			return nil, err
		}
		if query.Repository == nil {
			return nil, fmt.Errorf("repository '%s/%s' not found", owner, repo)
		}
		for i := range query.Repository.PlanningStatuses.Nodes {
			statuses = append(statuses, query.Repository.PlanningStatuses.Nodes[i].toIssueStatus())
		}
		if !query.Repository.PlanningStatuses.PageInfo.HasNextPage {
			return statuses, nil
		}
		variables["cursor"] = githubv4.NewString(query.Repository.PlanningStatuses.PageInfo.EndCursor)
	}
}

// GetIssueStatus returns an issue's native status. It returns an error when the
// number identifies a pull request or no issue exists.
func (g *GitHubClient) GetIssueStatus(ctx context.Context, owner, repo string, number int) (*IssueStatus, error) {
	graphql, err := g.GetOrCreateGraphQLClient()
	if err != nil {
		return nil, err
	}

	var query struct {
		Repository *struct {
			IssueOrPullRequest struct {
				Typename githubv4.String `graphql:"__typename"`
				AsIssue  struct {
					Status *planningStatusGraphQL
				} `graphql:"... on Issue"`
			} `graphql:"issueOrPullRequest(number: $number)"`
		} `graphql:"repository(owner: $owner, name: $repo)"`
	}
	variables := map[string]any{
		"owner":  githubv4.String(owner),
		"repo":   githubv4.String(repo),
		"number": githubv4.Int(number),
	}
	if err := graphql.Query(ctx, &query, variables); err != nil {
		return nil, err
	}
	if query.Repository == nil {
		return nil, fmt.Errorf("repository '%s/%s' not found", owner, repo)
	}
	switch string(query.Repository.IssueOrPullRequest.Typename) {
	case "Issue":
		return query.Repository.IssueOrPullRequest.AsIssue.Status.toIssueStatus(), nil
	case "PullRequest":
		return nil, fmt.Errorf("#%d is a pull request, not an issue", number)
	default:
		return nil, fmt.Errorf("issue #%d not found", number)
	}
}

// CreateIssueInput is the input for creating an issue with an initial status.
type CreateIssueInput struct {
	RepositoryID githubv4.ID     `json:"repositoryId"`
	Title        githubv4.String `json:"title"`
	Body         githubv4.String `json:"body"`
	StatusID     githubv4.ID     `json:"statusId"`
}

// CreateIssueWithStatus creates an issue and assigns its initial repository status.
func (g *GitHubClient) CreateIssueWithStatus(ctx context.Context, owner, repo, title, body, statusID string) (*IssueWithStatus, error) {
	if statusID == "" {
		return nil, fmt.Errorf("issue status ID is empty")
	}
	repositoryID, err := g.GetRepositoryNodeID(ctx, owner, repo)
	if err != nil {
		return nil, err
	}
	if repositoryID == nil {
		return nil, fmt.Errorf("repository '%s/%s' not found", owner, repo)
	}

	graphql, err := g.GetOrCreateGraphQLClient()
	if err != nil {
		return nil, err
	}
	var mutation struct {
		CreateIssue struct {
			Issue *issueWithStatusGraphQL
		} `graphql:"createIssue(input: $input)"`
	}
	input := CreateIssueInput{
		RepositoryID: repositoryID,
		Title:        githubv4.String(title),
		Body:         githubv4.String(body),
		StatusID:     githubv4.ID(statusID),
	}
	if err := graphql.Mutate(ctx, &mutation, input, nil); err != nil {
		return nil, err
	}
	created := mutation.CreateIssue.Issue.toIssueWithStatus()
	if created == nil {
		return nil, fmt.Errorf("createIssue mutation returned no issue")
	}
	return created, nil
}

// SetIssueStatusInput is the input for assigning a native status to an issue.
type SetIssueStatusInput struct {
	IssueID          githubv4.ID  `json:"issueId"`
	StatusID         githubv4.ID  `json:"statusId"`
	DuplicateIssueID *githubv4.ID `json:"duplicateIssueId,omitempty"`
}

// SetIssueStatus assigns a repository status to an issue. duplicateIssueID is
// only used when the selected status identifies the issue as a duplicate.
func (g *GitHubClient) SetIssueStatus(ctx context.Context, issueID, statusID, duplicateIssueID string) (*IssueWithStatus, error) {
	if issueID == "" {
		return nil, fmt.Errorf("issue ID is empty")
	}
	if statusID == "" {
		return nil, fmt.Errorf("issue status ID is empty")
	}
	input := SetIssueStatusInput{
		IssueID:  githubv4.ID(issueID),
		StatusID: githubv4.ID(statusID),
	}
	if duplicateIssueID != "" {
		id := githubv4.ID(duplicateIssueID)
		input.DuplicateIssueID = &id
	}

	graphql, err := g.GetOrCreateGraphQLClient()
	if err != nil {
		return nil, err
	}
	var mutation struct {
		SetIssueStatus struct {
			Issue *issueWithStatusGraphQL
		} `graphql:"setIssueStatus(input: $input)"`
	}
	if err := graphql.Mutate(ctx, &mutation, input, nil); err != nil {
		return nil, err
	}
	updated := mutation.SetIssueStatus.Issue.toIssueWithStatus()
	if updated == nil {
		return nil, fmt.Errorf("setIssueStatus mutation returned no issue")
	}
	return updated, nil
}
