package client

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-github/v93/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDownloadCopilotUserDailyMetricsWithPullRequests(t *testing.T) {
	ndjson := strings.Join([]string{
		`{"user_id":1,"user_login":"user1","day":"2024-01-01","pull_requests":{"total_created":2,"total_reviewed":8}}`,
		`{"user_id":2,"user_login":"user2","day":"2024-01-01","pull_requests":{"total_created":5,"total_reviewed":15}}`,
		`{"user_id":3,"user_login":"user3","day":"2024-01-01"}`,
	}, "\n")

	testCases := []struct {
		name            string
		responseBody    string
		expectedCount   int
		expectedPR1     *github.CopilotMetricsPullRequests
		expectedPR3     *github.CopilotMetricsPullRequests
		expectedErr     bool
		maxRetryBackoff time.Duration
	}{
		{
			name:          "valid NDJSON with pull_requests",
			responseBody:  ndjson,
			expectedCount: 3,
			expectedPR1: &github.CopilotMetricsPullRequests{
				TotalCreated:  github.Ptr(2),
				TotalReviewed: github.Ptr(8),
			},
			expectedPR3: nil,
			expectedErr: false,
		},
		{
			name:          "empty response",
			responseBody:  "",
			expectedCount: 0,
			expectedErr:   false,
		},
		{
			name:          "malformed JSON",
			responseBody:  `{"user_id":1,"user_login":"user1","day":"2024-01-01"invalid}`,
			expectedCount: 0,
			expectedErr:   true,
		},
		{
			name:          "single valid record",
			responseBody:  `{"user_id":1,"user_login":"user1","day":"2024-01-01","pull_requests":{"total_created":1,"total_reviewed":4}}`,
			expectedCount: 1,
			expectedPR1: &github.CopilotMetricsPullRequests{
				TotalCreated:  github.Ptr(1),
				TotalReviewed: github.Ptr(4),
			},
			expectedErr: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			raw := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.Header.Get("Authorization") != "" {
					t.Error("expected no Authorization header for pre-signed URL")
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(tc.responseBody)),
					Header:     http.Header{"Content-Type": []string{"application/x-ndjson"}},
					Request:    r,
				}, nil
			})
			g := newTestClient(t, "https://api.example.test/", &authInjectingTransport{raw: raw, token: "secret"})

			ctx := context.Background()
			records, err := g.DownloadCopilotUserDailyMetricsWithPullRequests(ctx, "https://reports.example.test/users.json?sig=fake")

			if (err != nil) != tc.expectedErr {
				t.Fatalf("expected error=%v, got error=%v", tc.expectedErr, err)
			}

			if len(records) != tc.expectedCount {
				t.Fatalf("expected %d records, got %d", tc.expectedCount, len(records))
			}

			if tc.expectedCount > 0 && tc.expectedPR1 != nil {
				if records[0].PullRequests == nil {
					t.Fatal("expected PullRequests to be set for first record")
				}
				assert.Equal(t, tc.expectedPR1.TotalCreated, records[0].PullRequests.TotalCreated)
				assert.Equal(t, tc.expectedPR1.TotalReviewed, records[0].PullRequests.TotalReviewed)
			}

			if tc.expectedCount >= 3 && tc.expectedPR3 == nil {
				if records[2].PullRequests != nil {
					t.Errorf("expected no PullRequests for third record, got %+v", records[2].PullRequests)
				}
			}
		})
	}
}

func TestDownloadCopilotUserPeriodicMetricsWithPullRequests(t *testing.T) {
	ndjson := `{"user_id":1,"user_login":"user1","pull_requests":{"total_created":10,"total_reviewed":40}}` + "\n" +
		`{"user_id":2,"user_login":"user2","pull_requests":{"total_created":20,"total_reviewed":80}}`

	raw := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "" {
			t.Error("expected no Authorization header for pre-signed URL")
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(ndjson)),
			Header:     http.Header{"Content-Type": []string{"application/x-ndjson"}},
			Request:    r,
		}, nil
	})
	g := newTestClient(t, "https://api.example.test/", &authInjectingTransport{raw: raw, token: "secret"})

	ctx := context.Background()
	records, err := g.DownloadCopilotUserPeriodicMetricsWithPullRequests(ctx, "https://reports.example.test/users.json?sig=fake")

	require.NoError(t, err)
	require.Len(t, records, 2)

	require.NotNil(t, records[0].PullRequests)
	assert.Equal(t, 10, *records[0].PullRequests.TotalCreated)
	assert.Equal(t, 40, *records[0].PullRequests.TotalReviewed)

	require.NotNil(t, records[1].PullRequests)
	assert.Equal(t, 20, *records[1].PullRequests.TotalCreated)
	assert.Equal(t, 80, *records[1].PullRequests.TotalReviewed)
}

func TestDownloadCopilotUserDailyMetricsWithPullRequestsRetry(t *testing.T) {
	orig := copilotMetricsRetryBackoff
	copilotMetricsRetryBackoff = func(int) time.Duration { return time.Millisecond }
	t.Cleanup(func() { copilotMetricsRetryBackoff = orig })

	call := 0
	raw := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		call++
		if call < 2 {
			return &http.Response{
				StatusCode: http.StatusServiceUnavailable,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     http.Header{},
				Request:    r,
			}, nil
		}
		responseBody := `{"user_id":1,"user_login":"user1","day":"2024-01-01","pull_requests":{"total_created":1,"total_reviewed":2}}`
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(responseBody)),
			Header:     http.Header{"Content-Type": []string{"application/x-ndjson"}},
			Request:    r,
		}, nil
	})
	g := newTestClient(t, "https://api.example.test/", &authInjectingTransport{raw: raw, token: "secret"})

	ctx := context.Background()
	records, err := g.DownloadCopilotUserDailyMetricsWithPullRequests(ctx, "https://reports.example.test/users.json?sig=fake")

	require.NoError(t, err)
	assert.Equal(t, 2, call, "expected retry to happen")
	require.Len(t, records, 1)
	require.NotNil(t, records[0].PullRequests)
	assert.Equal(t, 1, *records[0].PullRequests.TotalCreated)
	assert.Equal(t, 2, *records[0].PullRequests.TotalReviewed)
}

func TestDownloadCopilotUserDailyMetricsWithPullRequestsOmitsGitHubAuthorization(t *testing.T) {
	var gotAuth []string
	raw := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		gotAuth = append(gotAuth, r.Header.Get("Authorization"))
		body := `{"user_id":1,"user_login":"user1","day":"2024-01-01","pull_requests":{"total_created":1,"total_reviewed":2}}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}, Request: r}, nil
	})
	g := newTestClient(t, "https://api.example.test/", &authInjectingTransport{raw: raw, token: "secret"})

	ctx := context.Background()
	records, err := g.DownloadCopilotUserDailyMetricsWithPullRequests(ctx, "https://reports.example.test/users.json?sig=fake")
	require.NoError(t, err)
	require.Len(t, records, 1)

	assert.Equal(t, "", gotAuth[0], "pre-signed download links must not receive the GitHub token")
}
