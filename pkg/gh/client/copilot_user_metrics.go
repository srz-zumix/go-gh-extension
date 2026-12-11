package client

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/go-github/v93/github"
)

// CopilotUserDailyMetricsWithPullRequests extends CopilotUserDailyMetrics with pull request activity.
// The PullRequests field is not yet exposed by go-github.
type CopilotUserDailyMetricsWithPullRequests struct {
	*github.CopilotUserDailyMetrics
	PullRequests *github.CopilotMetricsPullRequests `json:"pull_requests,omitempty"`
}

// CopilotUserPeriodicMetricsWithPullRequests extends CopilotUserPeriodicMetrics with pull request activity.
// The PullRequests field is not yet exposed by go-github.
type CopilotUserPeriodicMetricsWithPullRequests struct {
	*github.CopilotUserPeriodicMetrics
	PullRequests *github.CopilotMetricsPullRequests `json:"pull_requests,omitempty"`
}

// UnmarshalJSON decodes a JSON object into CopilotUserDailyMetricsWithPullRequests, ensuring both
// the embedded metrics and the extended PullRequests field are populated.
func (c *CopilotUserDailyMetricsWithPullRequests) UnmarshalJSON(data []byte) error {
	type alias struct {
		*github.CopilotUserDailyMetrics
		PullRequests *github.CopilotMetricsPullRequests `json:"pull_requests,omitempty"`
	}
	aux := &alias{CopilotUserDailyMetrics: &github.CopilotUserDailyMetrics{}}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	c.CopilotUserDailyMetrics = aux.CopilotUserDailyMetrics
	c.PullRequests = aux.PullRequests
	return nil
}

// UnmarshalJSON decodes a JSON object into CopilotUserPeriodicMetricsWithPullRequests, ensuring both
// the embedded metrics and the extended PullRequests field are populated.
func (c *CopilotUserPeriodicMetricsWithPullRequests) UnmarshalJSON(data []byte) error {
	type alias struct {
		*github.CopilotUserPeriodicMetrics
		PullRequests *github.CopilotMetricsPullRequests `json:"pull_requests,omitempty"`
	}
	aux := &alias{CopilotUserPeriodicMetrics: &github.CopilotUserPeriodicMetrics{}}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	c.CopilotUserPeriodicMetrics = aux.CopilotUserPeriodicMetrics
	c.PullRequests = aux.PullRequests
	return nil
}

// DownloadCopilotUserDailyMetricsWithPullRequests downloads a 1-day users metrics payload with pull request activity.
func (g *GitHubClient) DownloadCopilotUserDailyMetricsWithPullRequests(ctx context.Context, url string) ([]*CopilotUserDailyMetricsWithPullRequests, error) {
	return downloadCopilotMetrics(ctx, g, func(c *github.Client) ([]*CopilotUserDailyMetricsWithPullRequests, *github.Response, error) {
		return g.downloadUserDailyMetricsWithPullRequests(ctx, c, url)
	})
}

// DownloadCopilotUserPeriodicMetricsWithPullRequests downloads a multi-day users metrics payload with pull request activity.
func (g *GitHubClient) DownloadCopilotUserPeriodicMetricsWithPullRequests(ctx context.Context, url string) ([]*CopilotUserPeriodicMetricsWithPullRequests, error) {
	return downloadCopilotMetrics(ctx, g, func(c *github.Client) ([]*CopilotUserPeriodicMetricsWithPullRequests, *github.Response, error) {
		return g.downloadUserPeriodicMetricsWithPullRequests(ctx, c, url)
	})
}

func (g *GitHubClient) downloadUserDailyMetricsWithPullRequests(ctx context.Context, c *github.Client, url string) ([]*CopilotUserDailyMetricsWithPullRequests, *github.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	resp, err := c.Client().Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close() // nolint

	response := &github.Response{Response: resp}
	if err := github.CheckResponse(resp); err != nil {
		return nil, response, err
	}

	var records []*CopilotUserDailyMetricsWithPullRequests
	dec := json.NewDecoder(resp.Body)
	for {
		var record *CopilotUserDailyMetricsWithPullRequests
		err := dec.Decode(&record)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, response, err
		}
		records = append(records, record)
	}

	return records, response, nil
}

func (g *GitHubClient) downloadUserPeriodicMetricsWithPullRequests(ctx context.Context, c *github.Client, url string) ([]*CopilotUserPeriodicMetricsWithPullRequests, *github.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nil, err
	}

	resp, err := c.Client().Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close() // nolint

	response := &github.Response{Response: resp}
	if err := github.CheckResponse(resp); err != nil {
		return nil, response, err
	}

	var records []*CopilotUserPeriodicMetricsWithPullRequests
	dec := json.NewDecoder(resp.Body)
	for {
		var record *CopilotUserPeriodicMetricsWithPullRequests
		err := dec.Decode(&record)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, response, err
		}
		records = append(records, record)
	}

	return records, response, nil
}
