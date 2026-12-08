package client

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListPushRuleBypassRequests(t *testing.T) {
	opts := &ListPushRuleBypassRequestsOptions{
		Reviewer:      "fixture-reviewer",
		Requester:     "fixture-requester",
		TimePeriod:    "week",
		RequestStatus: "open",
	}
	tests := []struct {
		name      string
		path      string
		extraKey  string
		extraVal  string
		configure func(o *ListPushRuleBypassRequestsOptions)
		list      func(*GitHubClient, *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error)
	}{
		{
			name: "repository",
			path: "/repos/fixture-org/fixture-repo/bypass-requests/push-rules",
			list: func(g *GitHubClient, o *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error) {
				return g.ListRepositoryPushRuleBypassRequests(t.Context(), "fixture-org", "fixture-repo", o)
			},
		},
		{
			name:      "organization",
			path:      "/orgs/fixture-org/bypass-requests/push-rules",
			extraKey:  "repository_name",
			extraVal:  "fixture-repo",
			configure: func(o *ListPushRuleBypassRequestsOptions) { o.RepositoryName = "fixture-repo" },
			list: func(g *GitHubClient, o *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error) {
				return g.ListOrgPushRuleBypassRequests(t.Context(), "fixture-org", o)
			},
		},
		{
			name:      "enterprise",
			path:      "/enterprises/fixture-ent/bypass-requests/push-rules",
			extraKey:  "organization_name",
			extraVal:  "fixture-org",
			configure: func(o *ListPushRuleBypassRequestsOptions) { o.OrganizationName = "fixture-org" },
			list: func(g *GitHubClient, o *ListPushRuleBypassRequestsOptions) ([]*PushRuleBypassRequest, error) {
				return g.ListEnterprisePushRuleBypassRequests(t.Context(), "fixture-ent", o)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := *opts
			if tt.configure != nil {
				tt.configure(&o)
			}
			var pages []string
			transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				q := r.URL.Query()
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, tt.path, r.URL.Path)
				assert.Equal(t, bypassRequestsAPIVersion, r.Header.Get("X-GitHub-Api-Version"))
				assert.Equal(t, "fixture-reviewer", q.Get("reviewer"))
				assert.Equal(t, "fixture-requester", q.Get("requester"))
				assert.Equal(t, "week", q.Get("time_period"))
				assert.Equal(t, "open", q.Get("request_status"))
				assert.Equal(t, "100", q.Get("per_page"))
				if tt.extraKey != "" {
					assert.Equal(t, tt.extraVal, q.Get(tt.extraKey))
				}
				page := q.Get("page")
				pages = append(pages, page)
				headers := make(http.Header)
				body := `[{"id":2,"number":20}]`
				if page == "" {
					headers.Set("Link", `<https://api.example.test`+tt.path+`?page=2>; rel="next"`)
					body = `[{"id":1,"number":10,"status":"open","data":[{"ruleset_id":5,"ruleset_name":"fixture-ruleset","total_violations":3,"rule_type":"file_path_restriction"}]}]`
				}
				return &http.Response{StatusCode: http.StatusOK, Header: headers, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
			})
			g := newTestClient(t, "https://api.example.test/", transport)
			requests, err := tt.list(g, &o)
			require.NoError(t, err)
			assert.Equal(t, []string{"", "2"}, pages)
			assert.Zero(t, o.Page, "caller options must not be mutated")
			require.Len(t, requests, 2)
			assert.Equal(t, int64(10), *requests[0].Number)
			require.Len(t, requests[0].Data, 1)
			assert.Equal(t, "fixture-ruleset", *requests[0].Data[0].RulesetName)
			assert.Equal(t, int64(20), *requests[1].Number)
		})
	}
}

func TestGetRepositoryPushRuleBypassRequest(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/repos/fixture-org/fixture-repo/bypass-requests/push-rules/42", r.URL.Path)
		assert.Equal(t, bypassRequestsAPIVersion, r.Header.Get("X-GitHub-Api-Version"))
		body := `{"id":7,"number":42,"requester":{"actor_id":1,"actor_name":"fixture-requester"},"responses":[{"id":3,"reviewer":{"actor_id":2,"actor_name":"fixture-reviewer"},"status":"approved"}]}`
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	g := newTestClient(t, "https://api.example.test/", transport)
	request, err := g.GetRepositoryPushRuleBypassRequest(t.Context(), "fixture-org", "fixture-repo", 42)
	require.NoError(t, err)
	assert.Equal(t, int64(42), *request.Number)
	assert.Equal(t, "fixture-requester", *request.Requester.ActorName)
	require.Len(t, request.Responses, 1)
	assert.Equal(t, "approved", *request.Responses[0].Status)
}
