package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/google/go-github/v93/github"
)

// DependabotUpdateJobError is an error reported by a Dependabot version update job.
type DependabotUpdateJobError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// DependabotUpdateJob represents a Dependabot version update job.
type DependabotUpdateJob struct {
	JobID               int64                      `json:"job_id"`
	UpdateConfigID      int64                      `json:"update_config_id"`
	Status              string                     `json:"status"`
	FinishedAt          *github.Timestamp          `json:"finished_at,omitempty"`
	Trigger             string                     `json:"trigger"`
	PackageEcosystem    *string                    `json:"package_ecosystem,omitempty"`
	Directories         []string                   `json:"directories"`
	TargetBranch        string                     `json:"target_branch"`
	MultiEcosystemGroup *string                    `json:"multi_ecosystem_group,omitempty"`
	PullRequests        []int                      `json:"pull_requests"`
	Errors              []DependabotUpdateJobError `json:"errors"`
	HTMLURL             string                     `json:"html_url"`
}

// DependabotVersionUpdateRequest identifies the dependabot.yml entry to update.
type DependabotVersionUpdateRequest struct {
	PackageEcosystem string `json:"package_ecosystem"`
	Directory        string `json:"directory"`
	TargetBranch     string `json:"target_branch,omitempty"`
}

// TriggerDependabotVersionUpdate starts a Dependabot version update for one dependabot.yml entry.
// The returned status code is 201 for a newly started job, 202 for an unfinished existing job,
// or 200 for a finished existing job.
func (g *GitHubClient) TriggerDependabotVersionUpdate(ctx context.Context, owner, repo string, body *DependabotVersionUpdateRequest) (*DependabotUpdateJob, int, error) {
	u := fmt.Sprintf("repos/%s/%s/dependabot/updates", url.PathEscape(owner), url.PathEscape(repo))
	req, err := g.client.NewRequest(ctx, "POST", u, body)
	if err != nil {
		return nil, 0, err
	}

	job := new(DependabotUpdateJob)
	resp, err := g.client.Do(req, job)
	var accepted *github.AcceptedError
	if errors.As(err, &accepted) {
		// go-github reports 202 as an error, but the body still holds the job.
		if err := json.Unmarshal(accepted.Raw, job); err != nil {
			return nil, http.StatusAccepted, err
		}
		return job, http.StatusAccepted, nil
	}
	if err != nil {
		return nil, 0, err
	}
	return job, resp.StatusCode, nil
}

// GetDependabotUpdateJob gets a Dependabot version update job.
func (g *GitHubClient) GetDependabotUpdateJob(ctx context.Context, owner, repo string, jobID int64) (*DependabotUpdateJob, error) {
	u := fmt.Sprintf("repos/%s/%s/dependabot/updates/%d", url.PathEscape(owner), url.PathEscape(repo), jobID)
	req, err := g.client.NewRequest(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}

	job := new(DependabotUpdateJob)
	if _, err := g.client.Do(req, job); err != nil {
		return nil, err
	}
	return job, nil
}
