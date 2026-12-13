package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/shurcooL/githubv4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListRepositoryIssueStatuses(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Query     string `json:"query"`
			Variables struct {
				Owner  string  `json:"owner"`
				Repo   string  `json:"repo"`
				Cursor *string `json:"cursor"`
			} `json:"variables"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		assert.Contains(t, request.Query, "planningStatuses(first: 100, after: $cursor)")
		assert.Contains(t, request.Query, "category{key,name,state,stateReason}")
		assert.Equal(t, "sample-owner", request.Variables.Owner)
		assert.Equal(t, "sample-repo", request.Variables.Repo)
		requestCount++
		if requestCount == 1 {
			assert.Nil(t, request.Variables.Cursor)
			_, err := fmt.Fprint(w, `{"data":{"repository":{"planningStatuses":{"nodes":[{"id":"status-1","name":"Ready","category":{"key":"planned","name":"Planned","state":"OPEN","stateReason":null}}],"pageInfo":{"endCursor":"cursor-1","hasNextPage":true}}}}}`)
			assert.NoError(t, err)
			return
		}
		require.NotNil(t, request.Variables.Cursor)
		assert.Equal(t, "cursor-1", *request.Variables.Cursor)
		_, err := fmt.Fprint(w, `{"data":{"repository":{"planningStatuses":{"nodes":[{"id":"status-2","name":"Finished","category":{"key":"completed","name":"Completed","state":"CLOSED","stateReason":"COMPLETED"}}],"pageInfo":{"endCursor":"cursor-2","hasNextPage":false}}}}}`)
		assert.NoError(t, err)
	}))
	defer server.Close()

	g := newTestClient(t, server.URL, server.Client().Transport)
	g.graphql = githubv4.NewEnterpriseClient(server.URL, server.Client())
	statuses, err := g.ListRepositoryIssueStatuses(context.Background(), "sample-owner", "sample-repo")
	require.NoError(t, err)
	require.Len(t, statuses, 2)
	assert.Equal(t, IssueStatus{
		ID:   "status-1",
		Name: "Ready",
		Category: IssueStatusCategory{
			Key:   "planned",
			Name:  "Planned",
			State: "OPEN",
		},
	}, *statuses[0])
	require.NotNil(t, statuses[1].Category.StateReason)
	assert.Equal(t, "COMPLETED", *statuses[1].Category.StateReason)
	assert.Equal(t, 2, requestCount)
}

func TestGetIssueStatus(t *testing.T) {
	tests := []struct {
		name       string
		response   string
		wantStatus *IssueStatus
		wantError  string
	}{
		{
			name:     "issue",
			response: `{"data":{"repository":{"issueOrPullRequest":{"__typename":"Issue","id":"issue-1","number":42,"title":"Example","body":"Details","url":"https://github.com/sample-owner/sample-repo/issues/42","repository":{"name":"sample-repo","owner":{"login":"sample-owner"}},"status":{"id":"status-1","name":"Working","category":{"key":"started","name":"In progress","state":"OPEN","stateReason":null}}}}}}`,
			wantStatus: &IssueStatus{
				ID:   "status-1",
				Name: "Working",
				Category: IssueStatusCategory{
					Key:   "started",
					Name:  "In progress",
					State: "OPEN",
				},
			},
		},
		{
			name:     "issue without status",
			response: `{"data":{"repository":{"issueOrPullRequest":{"__typename":"Issue","id":"issue-1","number":42,"title":"Example","body":"Details","url":"https://github.com/sample-owner/sample-repo/issues/42","repository":{"name":"sample-repo","owner":{"login":"sample-owner"}},"status":null}}}}`,
		},
		{
			name:      "pull request",
			response:  `{"data":{"repository":{"issueOrPullRequest":{"__typename":"PullRequest"}}}}`,
			wantError: "is a pull request, not an issue",
		},
		{
			name:      "missing issue",
			response:  `{"data":{"repository":{"issueOrPullRequest":null}}}`,
			wantError: "not found",
		},
		{
			name:      "graphql error",
			response:  `{"data":{"repository":{"issueOrPullRequest":{"__typename":"Issue","id":"issue-1","number":42,"title":"Example","body":"Details","url":"https://github.com/sample-owner/sample-repo/issues/42","repository":{"name":"sample-repo","owner":{"login":"sample-owner"}},"status":null}}},"errors":[{"message":"Field 'status' doesn't exist on type 'Issue'"}]}`,
			wantError: "Field 'status' doesn't exist on type 'Issue'",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var request struct {
					Query     string `json:"query"`
					Variables struct {
						Number int `json:"number"`
					} `json:"variables"`
				}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
				assert.Contains(t, request.Query, "... on Issue")
				assert.Contains(t, request.Query, "issueOrPullRequest(number: $number)")
				assert.Contains(t, request.Query, "url,repository{name,owner{login}}")
				assert.Equal(t, 42, request.Variables.Number)
				_, err := fmt.Fprint(w, tt.response)
				assert.NoError(t, err)
			}))
			defer server.Close()

			g := newTestClient(t, server.URL, server.Client().Transport)
			g.graphql = githubv4.NewEnterpriseClient(server.URL, server.Client())
			result, err := g.GetIssueStatus(context.Background(), "sample-owner", "sample-repo", 42)
			if tt.wantError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
				assert.Nil(t, result)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, result)
			require.NotNil(t, result.Issue)
			assert.Equal(t, "issue-1", result.Issue.GetNodeID())
			assert.Equal(t, 42, result.Issue.GetNumber())
			assert.Equal(t, "Example", result.Issue.GetTitle())
			assert.Equal(t, "https://github.com/sample-owner/sample-repo/issues/42", result.Issue.GetHTMLURL())
			assert.Equal(t, "sample-owner/sample-repo", result.Issue.GetRepository().GetFullName())
			assert.Equal(t, "sample-owner", result.Issue.GetRepository().GetOwner().GetLogin())
			assert.Equal(t, tt.wantStatus, result.Status)
		})
	}
}

func TestSetIssueStatus(t *testing.T) {
	var requestInput struct {
		IssueID          string  `json:"issueId"`
		StatusID         string  `json:"statusId"`
		DuplicateIssueID *string `json:"duplicateIssueId"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Query     string `json:"query"`
			Variables struct {
				Input json.RawMessage `json:"input"`
			} `json:"variables"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		assert.Contains(t, request.Query, "$input:SetIssueStatusInput!")
		assert.Contains(t, request.Query, "setIssueStatus(input: $input)")
		require.NoError(t, json.Unmarshal(request.Variables.Input, &requestInput))
		_, err := fmt.Fprint(w, `{"data":{"setIssueStatus":{"issue":{"id":"issue-1","number":42,"title":"Example","body":"Details","status":{"id":"status-2","name":"Review","category":{"key":"started","name":"In progress","state":"OPEN","stateReason":null}}}}}}`)
		assert.NoError(t, err)
	}))
	defer server.Close()

	g := newTestClient(t, server.URL, server.Client().Transport)
	g.graphql = githubv4.NewEnterpriseClient(server.URL, server.Client())
	result, err := g.SetIssueStatus(context.Background(), "issue-1", "status-2", "duplicate-issue-1")
	require.NoError(t, err)
	assert.Equal(t, "issue-1", result.Issue.GetNodeID())
	assert.Equal(t, 42, result.Issue.GetNumber())
	assert.Equal(t, "Review", result.Status.Name)
	assert.Equal(t, "issue-1", requestInput.IssueID)
	assert.Equal(t, "status-2", requestInput.StatusID)
	require.NotNil(t, requestInput.DuplicateIssueID)
	assert.Equal(t, "duplicate-issue-1", *requestInput.DuplicateIssueID)
}

func TestCreateIssueWithStatus(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Query     string          `json:"query"`
			Variables json.RawMessage `json:"variables"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		requestCount++
		if strings.Contains(request.Query, "repository(owner: $owner, name: $repo)") {
			_, err := fmt.Fprint(w, `{"data":{"repository":{"id":"repository-1"}}}`)
			assert.NoError(t, err)
			return
		}

		assert.Contains(t, request.Query, "$input:CreateIssueInput!")
		assert.Contains(t, request.Query, "createIssue(input: $input)")
		var variables struct {
			Input struct {
				RepositoryID string `json:"repositoryId"`
				Title        string `json:"title"`
				Body         string `json:"body"`
				StatusID     string `json:"statusId"`
			} `json:"input"`
		}
		require.NoError(t, json.Unmarshal(request.Variables, &variables))
		assert.Equal(t, "repository-1", variables.Input.RepositoryID)
		assert.Equal(t, "Example issue", variables.Input.Title)
		assert.Equal(t, "Details", variables.Input.Body)
		assert.Equal(t, "status-1", variables.Input.StatusID)
		_, err := fmt.Fprint(w, `{"data":{"createIssue":{"issue":{"id":"issue-1","number":43,"title":"Example issue","body":"Details","status":{"id":"status-1","name":"Backlog","category":{"key":"backlog","name":"Backlog","state":"OPEN","stateReason":null}}}}}}`)
		assert.NoError(t, err)
	}))
	defer server.Close()

	g := newTestClient(t, server.URL, server.Client().Transport)
	g.graphql = githubv4.NewEnterpriseClient(server.URL, server.Client())
	created, err := g.CreateIssueWithStatus(context.Background(), "sample-owner", "sample-repo", "Example issue", "Details", "status-1")
	require.NoError(t, err)
	assert.Equal(t, "issue-1", created.Issue.GetNodeID())
	assert.Equal(t, 43, created.Issue.GetNumber())
	assert.Equal(t, "Backlog", created.Status.Name)
	assert.Equal(t, 2, requestCount)
}

func TestCreateIssueWithStatusRepositoryNotFound(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requestCount++
		_, err := fmt.Fprint(w, `{"data":{"repository":null}}`)
		assert.NoError(t, err)
	}))
	defer server.Close()

	g := newTestClient(t, server.URL, server.Client().Transport)
	g.graphql = githubv4.NewEnterpriseClient(server.URL, server.Client())
	_, err := g.CreateIssueWithStatus(context.Background(), "sample-owner", "sample-repo", "Example issue", "Details", "status-1")
	require.EqualError(t, err, "repository 'sample-owner/sample-repo' not found")
	assert.Equal(t, 1, requestCount)
}

func TestIssueStatusMutationsRejectEmptyIDs(t *testing.T) {
	g := &GitHubClient{}
	_, err := g.CreateIssueWithStatus(context.Background(), "owner", "repo", "title", "body", "")
	require.EqualError(t, err, "issue status ID is empty")
	_, err = g.SetIssueStatus(context.Background(), "", "status-1", "")
	require.EqualError(t, err, "issue ID is empty")
	_, err = g.SetIssueStatus(context.Background(), "issue-1", "", "")
	require.EqualError(t, err, "issue status ID is empty")
}

func TestListPullRequestClosingIssuesWithStatus(t *testing.T) {
	var cursors []*string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Query     string `json:"query"`
			Variables struct {
				Owner  string  `json:"owner"`
				Repo   string  `json:"repo"`
				Number int     `json:"number"`
				Cursor *string `json:"cursor"`
			} `json:"variables"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&request))
		assert.Contains(t, request.Query, "issueOrPullRequest(number: $number)")
		assert.Contains(t, request.Query, "... on PullRequest")
		assert.Contains(t, request.Query, "closingIssuesReferences(first: 100, after: $cursor)")
		assert.Equal(t, "sample-owner", request.Variables.Owner)
		assert.Equal(t, "sample-repo", request.Variables.Repo)
		assert.Equal(t, 10, request.Variables.Number)
		cursors = append(cursors, request.Variables.Cursor)
		var err error
		if len(cursors) == 1 {
			_, err = fmt.Fprint(w, `{"data":{"repository":{"issueOrPullRequest":{"__typename":"PullRequest","closingIssuesReferences":{"nodes":[{"id":"issue-1","number":7,"title":"Same repository","body":"","url":"https://github.com/sample-owner/sample-repo/issues/7","repository":{"name":"sample-repo","owner":{"login":"sample-owner"}},"status":{"id":"status-1","name":"In review","category":{"key":"started","name":"Started","state":"OPEN","stateReason":null}}}],"pageInfo":{"endCursor":"cursor-1","hasNextPage":true}}}}}}`)
		} else {
			_, err = fmt.Fprint(w, `{"data":{"repository":{"issueOrPullRequest":{"__typename":"PullRequest","closingIssuesReferences":{"nodes":[null,{"id":"issue-2","number":7,"title":"Other repository","body":"","url":"https://github.com/other-owner/other-repo/issues/7","repository":{"name":"other-repo","owner":{"login":"other-owner"}},"status":null}],"pageInfo":{"endCursor":"cursor-2","hasNextPage":false}}}}}}`)
		}
		assert.NoError(t, err)
	}))
	defer server.Close()

	g := newTestClient(t, server.URL, server.Client().Transport)
	g.graphql = githubv4.NewEnterpriseClient(server.URL, server.Client())
	issues, err := g.ListPullRequestClosingIssuesWithStatus(context.Background(), "sample-owner", "sample-repo", 10)
	require.NoError(t, err)
	require.Len(t, cursors, 2)
	assert.Nil(t, cursors[0])
	require.NotNil(t, cursors[1])
	assert.Equal(t, "cursor-1", *cursors[1])

	require.Len(t, issues, 2)
	assert.Equal(t, 7, issues[0].Issue.GetNumber())
	assert.Equal(t, "sample-owner/sample-repo", issues[0].Issue.GetRepository().GetFullName())
	assert.Equal(t, "https://github.com/sample-owner/sample-repo/issues/7", issues[0].Issue.GetHTMLURL())
	require.NotNil(t, issues[0].Status)
	assert.Equal(t, "In review", issues[0].Status.Name)
	assert.Equal(t, 7, issues[1].Issue.GetNumber())
	assert.Equal(t, "other-owner/other-repo", issues[1].Issue.GetRepository().GetFullName())
	assert.Equal(t, "https://github.com/other-owner/other-repo/issues/7", issues[1].Issue.GetHTMLURL())
	assert.Nil(t, issues[1].Status)
}

func TestListPullRequestClosingIssuesWithStatusResults(t *testing.T) {
	const firstPage = `{"data":{"repository":{"issueOrPullRequest":{"__typename":"PullRequest","closingIssuesReferences":{"nodes":[{"id":"issue-1","number":7,"title":"Example","body":"","url":"https://github.com/sample-owner/sample-repo/issues/7","repository":{"name":"sample-repo","owner":{"login":"sample-owner"}},"status":null}],"pageInfo":{"endCursor":"cursor-1","hasNextPage":true}}}}}}`
	tests := []struct {
		name         string
		responses    []string
		wantError    string
		wantRequests int
	}{
		{
			name:         "no linked issues",
			responses:    []string{`{"data":{"repository":{"issueOrPullRequest":{"__typename":"PullRequest","closingIssuesReferences":{"nodes":[],"pageInfo":{"endCursor":null,"hasNextPage":false}}}}}}`},
			wantRequests: 1,
		},
		{
			name:         "issue number",
			responses:    []string{`{"data":{"repository":{"issueOrPullRequest":{"__typename":"Issue"}}}}`},
			wantError:    "#10 is an issue, not a pull request",
			wantRequests: 1,
		},
		{
			name:         "missing pull request",
			responses:    []string{`{"data":{"repository":{"issueOrPullRequest":null}}}`},
			wantError:    "pull request #10 not found",
			wantRequests: 1,
		},
		{
			name:         "missing repository",
			responses:    []string{`{"data":{"repository":null}}`},
			wantError:    "repository 'sample-owner/sample-repo' not found",
			wantRequests: 1,
		},
		{
			name:         "null connection",
			responses:    []string{`{"data":{"repository":{"issueOrPullRequest":{"__typename":"PullRequest","closingIssuesReferences":null}}}}`},
			wantError:    "closing issue references of pull request #10 are unavailable",
			wantRequests: 1,
		},
		{
			name: "second page error",
			responses: []string{
				firstPage,
				`{"data":{"repository":{"issueOrPullRequest":{"__typename":"PullRequest","closingIssuesReferences":null}}},"errors":[{"message":"Something went wrong while executing your query."}]}`,
			},
			wantError:    "Something went wrong while executing your query.",
			wantRequests: 2,
		},
		{
			name:         "empty cursor",
			responses:    []string{`{"data":{"repository":{"issueOrPullRequest":{"__typename":"PullRequest","closingIssuesReferences":{"nodes":[],"pageInfo":{"endCursor":null,"hasNextPage":true}}}}}}`},
			wantError:    "non-advancing page cursor",
			wantRequests: 1,
		},
		{
			name:         "repeated cursor",
			responses:    []string{firstPage, firstPage},
			wantError:    "non-advancing page cursor",
			wantRequests: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requestCount := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				require.Less(t, requestCount, len(tt.responses))
				_, err := fmt.Fprint(w, tt.responses[requestCount])
				requestCount++
				assert.NoError(t, err)
			}))
			defer server.Close()

			g := newTestClient(t, server.URL, server.Client().Transport)
			g.graphql = githubv4.NewEnterpriseClient(server.URL, server.Client())
			issues, err := g.ListPullRequestClosingIssuesWithStatus(context.Background(), "sample-owner", "sample-repo", 10)
			assert.Equal(t, tt.wantRequests, requestCount)
			if tt.wantError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
				assert.Nil(t, issues)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, issues)
			assert.Empty(t, issues)
		})
	}
}
