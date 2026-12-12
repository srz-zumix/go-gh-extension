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
			response: `{"data":{"repository":{"issueOrPullRequest":{"__typename":"Issue","status":{"id":"status-1","name":"Working","category":{"key":"started","name":"In progress","state":"OPEN","stateReason":null}}}}}}`,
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
			name:      "pull request",
			response:  `{"data":{"repository":{"issueOrPullRequest":{"__typename":"PullRequest"}}}}`,
			wantError: "is a pull request, not an issue",
		},
		{
			name:      "missing issue",
			response:  `{"data":{"repository":{"issueOrPullRequest":null}}}`,
			wantError: "not found",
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
				assert.Equal(t, 42, request.Variables.Number)
				_, err := fmt.Fprint(w, tt.response)
				assert.NoError(t, err)
			}))
			defer server.Close()

			g := newTestClient(t, server.URL, server.Client().Transport)
			g.graphql = githubv4.NewEnterpriseClient(server.URL, server.Client())
			status, err := g.GetIssueStatus(context.Background(), "sample-owner", "sample-repo", 42)
			if tt.wantError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantStatus, status)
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
