package client

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testDependabotUpdateJob = `{"job_id":42,"update_config_id":7,"status":"%s","finished_at":null,"trigger":"api","package_ecosystem":"github-actions","directories":["/"],"target_branch":"tmp","multi_ecosystem_group":null,"pull_requests":[12],"errors":[{"type":"t","message":"m"}],"html_url":"https://github.com/owner/repo/network/updates/42"}`

func TestTriggerDependabotVersionUpdate(t *testing.T) {
	for _, tc := range []struct {
		name       string
		statusCode int
		status     string
	}{
		{"started", http.StatusCreated, "queued"},
		{"unfinished existing job", http.StatusAccepted, "in_progress"},
		{"finished existing job", http.StatusOK, "completed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var gotMethod, gotPath string
			var gotBody map[string]any
			tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				gotMethod, gotPath = r.Method, r.URL.EscapedPath()
				require.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
				return &http.Response{
					StatusCode: tc.statusCode,
					Header:     make(http.Header),
					Body:       io.NopCloser(strings.NewReader(strings.Replace(testDependabotUpdateJob, "%s", tc.status, 1))),
					Request:    r,
				}, nil
			})
			g := newTestClient(t, "https://api.github.com/", tr)

			job, status, err := g.TriggerDependabotVersionUpdate(t.Context(), "owner", "repo", &DependabotVersionUpdateRequest{
				PackageEcosystem: "github-actions", Directory: "/", TargetBranch: "tmp",
			})
			require.NoError(t, err)
			assert.Equal(t, http.MethodPost, gotMethod)
			assert.Equal(t, "/repos/owner/repo/dependabot/updates", gotPath)
			assert.Equal(t, map[string]any{"package_ecosystem": "github-actions", "directory": "/", "target_branch": "tmp"}, gotBody)
			assert.Equal(t, tc.statusCode, status)
			assert.Equal(t, int64(42), job.JobID)
			assert.Equal(t, tc.status, job.Status)
			assert.Equal(t, []int{12}, job.PullRequests)
			assert.Equal(t, []DependabotUpdateJobError{{Type: "t", Message: "m"}}, job.Errors)
		})
	}
}

func TestTriggerDependabotVersionUpdateOmitsEmptyTargetBranch(t *testing.T) {
	var gotBody map[string]any
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&gotBody))
		return &http.Response{
			StatusCode: http.StatusCreated,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(strings.Replace(testDependabotUpdateJob, "%s", "queued", 1))),
			Request:    r,
		}, nil
	})
	g := newTestClient(t, "https://api.github.com/", tr)

	_, _, err := g.TriggerDependabotVersionUpdate(t.Context(), "owner", "repo", &DependabotVersionUpdateRequest{PackageEcosystem: "npm", Directory: "/"})
	require.NoError(t, err)
	assert.NotContains(t, gotBody, "target_branch")
}

func TestGetDependabotUpdateJob(t *testing.T) {
	var gotMethod, gotPath string
	tr := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotMethod, gotPath = r.Method, r.URL.EscapedPath()
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(strings.Replace(testDependabotUpdateJob, "%s", "failed", 1))),
			Request:    r,
		}, nil
	})
	g := newTestClient(t, "https://api.github.com/", tr)

	job, err := g.GetDependabotUpdateJob(t.Context(), "owner", "repo", 42)
	require.NoError(t, err)
	assert.Equal(t, http.MethodGet, gotMethod)
	assert.Equal(t, "/repos/owner/repo/dependabot/updates/42", gotPath)
	assert.Equal(t, "failed", job.Status)
	assert.Equal(t, "https://github.com/owner/repo/network/updates/42", job.HTMLURL)
}
