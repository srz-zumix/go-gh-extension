package gh

import (
	"context"
	"net/http"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

// Dependabot version update job statuses.
const (
	DependabotUpdateJobStatusQueued              = "queued"
	DependabotUpdateJobStatusInProgress          = "in_progress"
	DependabotUpdateJobStatusCompleted           = "completed"
	DependabotUpdateJobStatusCompletedWithErrors = "completed_with_errors"
	DependabotUpdateJobStatusFailed              = "failed"
	DependabotUpdateJobStatusCancelled           = "cancelled"
)

// IsDependabotUpdateJobFinished reports whether a Dependabot version update job has finished.
func IsDependabotUpdateJobFinished(job *client.DependabotUpdateJob) bool {
	if job == nil {
		return false
	}
	switch job.Status {
	case DependabotUpdateJobStatusCompleted, DependabotUpdateJobStatusCompletedWithErrors,
		DependabotUpdateJobStatusFailed, DependabotUpdateJobStatusCancelled:
		return true
	}
	return false
}

// TriggerDependabotVersionUpdate starts a Dependabot version update for the dependabot.yml entry
// identified by its package ecosystem, a directory it covers, and its target branch (wrapper).
// targetBranch may be empty to use the repository's default branch. started is true only when
// a new job was started; otherwise the entry's latest existing job is returned.
func TriggerDependabotVersionUpdate(ctx context.Context, g *GitHubClient, repo repository.Repository, packageEcosystem, directory, targetBranch string) (job *client.DependabotUpdateJob, started bool, err error) {
	job, status, err := g.TriggerDependabotVersionUpdate(ctx, repo.Owner, repo.Name, &client.DependabotVersionUpdateRequest{
		PackageEcosystem: packageEcosystem,
		Directory:        directory,
		TargetBranch:     targetBranch,
	})
	if err != nil {
		return nil, false, err
	}
	return job, status == http.StatusCreated, nil
}

// GetDependabotUpdateJob gets a Dependabot version update job (wrapper).
func GetDependabotUpdateJob(ctx context.Context, g *GitHubClient, repo repository.Repository, jobID int64) (*client.DependabotUpdateJob, error) {
	return g.GetDependabotUpdateJob(ctx, repo.Owner, repo.Name, jobID)
}
