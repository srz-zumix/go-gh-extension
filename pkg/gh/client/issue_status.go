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
	ID         githubv4.ID
	Number     githubv4.Int
	Title      githubv4.String
	Body       githubv4.String
	URL        githubv4.String `graphql:"url"`
	Repository struct {
		Name  githubv4.String
		Owner struct {
			Login githubv4.String
		}
	}
	Status *planningStatusGraphQL
}

func (i *issueWithStatusGraphQL) toIssueWithStatus() *IssueWithStatus {
	if i == nil {
		return nil
	}
	owner := string(i.Repository.Owner.Login)
	name := string(i.Repository.Name)
	issue := &github.Issue{
		NodeID: github.Ptr(fmt.Sprint(i.ID)),
		Number: github.Ptr(int(i.Number)),
		Title:  github.Ptr(string(i.Title)),
		Body:   github.Ptr(string(i.Body)),
	}
	if i.URL != "" {
		issue.HTMLURL = github.Ptr(string(i.URL))
	}
	if owner != "" && name != "" {
		issue.Repository = &github.Repository{
			Name:     github.Ptr(name),
			FullName: github.Ptr(owner + "/" + name),
			Owner:    &github.User{Login: github.Ptr(owner)},
		}
	}
	return &IssueWithStatus{
		Issue:  issue,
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

// GetIssueStatus returns an issue together with its native status. Status is nil
// when the issue has no status assigned. It returns an error when the number
// identifies a pull request, no issue exists, or the server does not support the
// Issue.status field (the GraphQL query itself fails in that case).
func (g *GitHubClient) GetIssueStatus(ctx context.Context, owner, repo string, number int) (*IssueWithStatus, error) {
	graphql, err := g.GetOrCreateGraphQLClient()
	if err != nil {
		return nil, err
	}

	var query struct {
		Repository *struct {
			IssueOrPullRequest struct {
				Typename githubv4.String        `graphql:"__typename"`
				AsIssue  issueWithStatusGraphQL `graphql:"... on Issue"`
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
		return query.Repository.IssueOrPullRequest.AsIssue.toIssueWithStatus(), nil
	case "PullRequest":
		return nil, fmt.Errorf("#%d is a pull request, not an issue", number)
	default:
		return nil, fmt.Errorf("issue #%d not found", number)
	}
}

type pullRequestClosingIssuesQuery struct {
	Repository *struct {
		IssueOrPullRequest struct {
			Typename      githubv4.String `graphql:"__typename"`
			AsPullRequest struct {
				ClosingIssuesReferences *struct {
					Nodes    []*issueWithStatusGraphQL
					PageInfo struct {
						EndCursor   githubv4.String
						HasNextPage bool
					}
				} `graphql:"closingIssuesReferences(first: 100, after: $cursor)"`
			} `graphql:"... on PullRequest"`
		} `graphql:"issueOrPullRequest(number: $number)"`
	} `graphql:"repository(owner: $owner, name: $repo)"`
}

// ListPullRequestClosingIssuesWithStatus returns the issues a pull request may
// close, including manually linked issues, together with their native statuses.
// It returns an empty slice when no issue is linked, and an error when the
// number identifies an issue or no pull request exists.
func (g *GitHubClient) ListPullRequestClosingIssuesWithStatus(ctx context.Context, owner, repo string, number int) ([]*IssueWithStatus, error) {
	graphql, err := g.GetOrCreateGraphQLClient()
	if err != nil {
		return nil, err
	}

	variables := map[string]any{
		"owner":  githubv4.String(owner),
		"repo":   githubv4.String(repo),
		"number": githubv4.Int(number),
		"cursor": (*githubv4.String)(nil),
	}

	issues := []*IssueWithStatus{}
	previousCursor := ""
	for {
		// Decode each page into a fresh value so fields omitted or null on a
		// later page are not carried over from the previous one.
		var query pullRequestClosingIssuesQuery
		if err := graphql.Query(ctx, &query, variables); err != nil {
			return nil, err
		}
		if query.Repository == nil {
			return nil, fmt.Errorf("repository '%s/%s' not found", owner, repo)
		}
		switch string(query.Repository.IssueOrPullRequest.Typename) {
		case "PullRequest":
		case "Issue":
			return nil, fmt.Errorf("#%d is an issue, not a pull request", number)
		default:
			return nil, fmt.Errorf("pull request #%d not found", number)
		}
		references := query.Repository.IssueOrPullRequest.AsPullRequest.ClosingIssuesReferences
		if references == nil {
			return nil, fmt.Errorf("closing issue references of pull request #%d are unavailable", number)
		}
		for _, node := range references.Nodes {
			if node == nil {
				continue
			}
			issues = append(issues, node.toIssueWithStatus())
		}
		if !references.PageInfo.HasNextPage {
			return issues, nil
		}
		cursor := string(references.PageInfo.EndCursor)
		if cursor == "" || cursor == previousCursor {
			return nil, fmt.Errorf("closing issue references of pull request #%d returned a non-advancing page cursor", number)
		}
		previousCursor = cursor
		variables["cursor"] = githubv4.NewString(githubv4.String(cursor))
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
