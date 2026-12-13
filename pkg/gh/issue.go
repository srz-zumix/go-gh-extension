package gh

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/google/go-github/v93/github"
	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
)

// IssueIdentifier represents different ways to identify an issue.
//
// It can identify an issue by:
//   - Number: The issue number (set when identified by number or URL).
//   - URL: The issue URL (set when identified by URL).
//   - Repo: The repository containing the issue (set when identified by URL).
//
// Only one or a subset of these fields may be set depending on how the issue is identified.
type IssueIdentifier struct {
	Number *int                   // Issue number, set when identified by number or URL
	URL    *string                // Issue URL, set when identified by URL
	Repo   *repository.Repository // Repository, set when identified by URL
}

func (ii *IssueIdentifier) String() string {
	repo := ""
	if ii.Repo != nil {
		repo = fmt.Sprintf("%s/%s ", ii.Repo.Owner, ii.Repo.Name)
	}
	if ii.Number != nil {
		return fmt.Sprintf("%s#%d", repo, *ii.Number)
	}
	if ii.URL != nil {
		return *ii.URL
	}
	return "<empty>"
}

// ParseIssueIdentifier parses a string that could be an issue number or URL
func ParseIssueIdentifier(input string) (*IssueIdentifier, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return &IssueIdentifier{}, nil
	}

	// Try to parse as issue number with # prefix (e.g., #123)
	if strings.HasPrefix(input, "#") {
		numStr := strings.TrimPrefix(input, "#")
		if num, err := strconv.Atoi(numStr); err == nil && num > 0 {
			return &IssueIdentifier{Number: &num}, nil
		}
	}

	// Try to parse as issue number
	if num, err := strconv.Atoi(input); err == nil && num > 0 {
		return &IssueIdentifier{Number: &num}, nil
	}

	// Try to parse as URL
	issueURL, err := parser.ParseIssueURL(input)
	if err != nil {
		return nil, err
	}
	if issueURL != nil {
		return &IssueIdentifier{
			Number: issueURL.Number,
			URL:    &input,
			Repo:   issueURL.Repo,
		}, nil
	}

	return nil, fmt.Errorf("unable to parse issue identifier: %s", input)
}

// FindIssueByIdentifier finds an issue by identifier (number or URL)
func FindIssueByIdentifier(ctx context.Context, g *GitHubClient, repo repository.Repository, identifier string) (*github.Issue, error) {
	issueID, err := ParseIssueIdentifier(identifier)
	if err != nil {
		return nil, err
	}
	if issueID.Repo == nil {
		issueID.Repo = &repo
	}

	// If we have an issue number, fetch it directly
	if issueID.Number != nil {
		return GetIssue(ctx, g, *issueID.Repo, *issueID.Number)
	}

	return nil, fmt.Errorf("unable to identify issue from: %s", issueID.String())
}

func GetIssue(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any) (*github.Issue, error) {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return nil, err
	}
	return g.GetIssueByNumber(ctx, repo.Owner, repo.Name, number)
}

// IssueOrPullRequestRef identifies an issue or pull request by its GraphQL node ID and type name.
type IssueOrPullRequestRef = client.IssueOrPullRequestRef

// GetIssueOrPullRequestNodeID resolves the GraphQL node ID of the issue or pull request with the
// given number. It returns nil when the number does not exist in the repository.
func GetIssueOrPullRequestNodeID(ctx context.Context, g *GitHubClient, repo repository.Repository, number int) (*IssueOrPullRequestRef, error) {
	return g.GetIssueOrPullRequestNodeID(ctx, repo.Owner, repo.Name, number)
}

func GetIssueNumber(issue any) (int, error) {
	switch t := issue.(type) {
	case string:
		return parser.GetIssueNumberFromString(t)
	case int:
		return t, nil
	case *github.Issue:
		return t.GetNumber(), nil
	case *github.PullRequest:
		return t.GetNumber(), nil
	default:
		return 0, fmt.Errorf("unsupported issue type: %T", issue)
	}
}

func SetIssueLabels(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any, labels []string) ([]*github.Label, error) {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return nil, fmt.Errorf("failed to parse issue number from '%s': %w", issue, err)
	}
	result, err := g.ReplaceIssueLabels(ctx, repo.Owner, repo.Name, number, labels)
	if err != nil {
		return nil, fmt.Errorf("failed to set labels for issue #%d in repository '%s/%s': %w", number, repo.Owner, repo.Name, err)
	}
	return result, nil
}

// CreateIssue creates a new issue in the given repository.
// Returns the created issue, including its node ID.
func CreateIssue(ctx context.Context, g *GitHubClient, repo repository.Repository, title, body string, labels []string) (*github.Issue, error) {
	return g.CreateIssue(ctx, repo.Owner, repo.Name, title, body, labels)
}

type IssueStatusCategory = client.IssueStatusCategory

type IssueStatus = client.IssueStatus

type IssueWithStatus = client.IssueWithStatus

// ListIssueStatuses lists the native issue statuses configured for a repository.
func ListIssueStatuses(ctx context.Context, g *GitHubClient, repo repository.Repository) ([]*IssueStatus, error) {
	return g.ListRepositoryIssueStatuses(ctx, repo.Owner, repo.Name)
}

// GetIssueStatus returns an issue together with its native status. Status is nil
// when the issue has no status assigned. It returns an error when the server does
// not support the Issue.status field.
func GetIssueStatus(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any) (*IssueWithStatus, error) {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return nil, fmt.Errorf("failed to parse issue number from '%v': %w", issue, err)
	}
	return g.GetIssueStatus(ctx, repo.Owner, repo.Name, number)
}

// SetIssueStatus assigns a native status to an issue. duplicateIssueID is the
// GraphQL node ID of the issue this issue duplicates, when applicable.
func SetIssueStatus(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any, statusID, duplicateIssueID string) (*IssueWithStatus, error) {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return nil, fmt.Errorf("failed to parse issue number from '%v': %w", issue, err)
	}
	ref, err := GetIssueOrPullRequestNodeID(ctx, g, repo, number)
	if err != nil {
		return nil, err
	}
	if ref == nil {
		return nil, fmt.Errorf("issue #%d not found", number)
	}
	if ref.Typename != "Issue" {
		return nil, fmt.Errorf("#%d is a pull request, not an issue", number)
	}
	return g.SetIssueStatus(ctx, ref.ID, statusID, duplicateIssueID)
}

// CreateIssueWithStatus creates an issue with its initial native status.
func CreateIssueWithStatus(ctx context.Context, g *GitHubClient, repo repository.Repository, title, body, statusID string) (*IssueWithStatus, error) {
	return g.CreateIssueWithStatus(ctx, repo.Owner, repo.Name, title, body, statusID)
}

func AddIssueLabels(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any, labels []string) ([]*github.Label, error) {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return nil, fmt.Errorf("failed to parse issue number from '%s': %w", issue, err)
	}
	result, err := g.AddIssueLabels(ctx, repo.Owner, repo.Name, number, labels)
	if err != nil {
		return nil, fmt.Errorf("failed to add labels to issue #%d in repository '%s/%s': %w", number, repo.Owner, repo.Name, err)
	}
	return result, nil
}

func RemoveIssueLabel(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any, label string) error {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return fmt.Errorf("failed to parse issue number from '%s': %w", issue, err)
	}
	err = g.RemoveIssueLabel(ctx, repo.Owner, repo.Name, number, label)
	if err != nil {
		return fmt.Errorf("failed to remove label '%s' from issue #%d in repository '%s/%s': %w", label, number, repo.Owner, repo.Name, err)
	}
	return nil
}

func RemoveIssueLabels(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any, label []string) ([]*github.Label, error) {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return nil, fmt.Errorf("failed to parse issue number from '%s': %w", issue, err)
	}

	i, err := g.GetIssueByNumber(ctx, repo.Owner, repo.Name, number)
	if err != nil {
		return nil, fmt.Errorf("failed to get issue #%d in repository '%s/%s': %w", number, repo.Owner, repo.Name, err)
	}
	var replaceLabels []string
	for _, l := range i.Labels {
		name := l.GetName()
		if slices.Contains(label, name) {
			continue
		}
		replaceLabels = append(replaceLabels, name)
	}
	return g.ReplaceIssueLabels(ctx, repo.Owner, repo.Name, number, replaceLabels)
}

func ClearIssueLabels(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any) error {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return fmt.Errorf("failed to parse issue number from '%s': %w", issue, err)
	}
	err = g.ClearIssueLabels(ctx, repo.Owner, repo.Name, number)
	if err != nil {
		return fmt.Errorf("failed to clear labels for issue #%d in repository '%s/%s': %w", number, repo.Owner, repo.Name, err)
	}
	return nil
}

// UpdateIssueBody replaces the body of an issue. The issues API also serves
// pull requests, so a pull request is accepted as well.
func UpdateIssueBody(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any, body string) (*github.Issue, error) {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return nil, fmt.Errorf("failed to parse issue number from '%v': %w", issue, err)
	}
	updated, err := g.UpdateIssueBody(ctx, repo.Owner, repo.Name, number, body)
	if err != nil {
		return nil, fmt.Errorf("failed to update body of issue #%d in repository '%s/%s': %w", number, repo.Owner, repo.Name, err)
	}
	return updated, nil
}

func CreateIssueComment(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any, body string) (*github.IssueComment, error) {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return nil, fmt.Errorf("failed to parse issue number from '%s': %w", issue, err)
	}
	comment, err := g.CreateIssueComment(ctx, repo.Owner, repo.Name, number, body)
	if err != nil {
		return nil, fmt.Errorf("failed to comment on issue #%d in repository '%s/%s': %w", number, repo.Owner, repo.Name, err)
	}
	return comment, nil
}

func DeleteIssueComment(ctx context.Context, g *GitHubClient, repo repository.Repository, comment any) error {
	commentID, err := GetCommentID(comment)
	if err != nil {
		return fmt.Errorf("failed to parse comment ID from '%s': %w", comment, err)
	}
	return g.DeleteIssueComment(ctx, repo.Owner, repo.Name, commentID)
}

func GetIssueComment(ctx context.Context, g *GitHubClient, repo repository.Repository, comment any) (*github.IssueComment, error) {
	commentID, err := GetCommentID(comment)
	if err != nil {
		return nil, fmt.Errorf("failed to parse comment ID from '%v': %w", comment, err)
	}
	c, err := g.GetIssueComment(ctx, repo.Owner, repo.Name, commentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get issue comment %d in repository '%s/%s': %w", commentID, repo.Owner, repo.Name, err)
	}
	return c, nil
}

func EditIssueComment(ctx context.Context, g *GitHubClient, repo repository.Repository, comment any, body string) (*github.IssueComment, error) {
	commentID, err := GetCommentID(comment)
	if err != nil {
		return nil, fmt.Errorf("failed to parse comment ID from '%s': %w", comment, err)
	}
	return g.EditIssueComment(ctx, repo.Owner, repo.Name, commentID, body)
}

func ListIssueComments(ctx context.Context, g *GitHubClient, repo repository.Repository, issue any) ([]*github.IssueComment, error) {
	number, err := GetIssueNumber(issue)
	if err != nil {
		return nil, fmt.Errorf("failed to parse issue number from '%s': %w", issue, err)
	}
	comments, err := g.ListIssueComments(ctx, repo.Owner, repo.Name, number)
	if err != nil {
		return nil, fmt.Errorf("failed to list comments for issue #%d in repository '%s/%s': %w", number, repo.Owner, repo.Name, err)
	}
	return comments, nil
}

func GetCommentID(comment any) (int64, error) {
	switch c := comment.(type) {
	case *github.IssueComment:
		return c.GetID(), nil
	case *github.PullRequestComment:
		return c.GetID(), nil
	case *CopilotAttributedPullRequestComment:
		if c == nil {
			return 0, nil
		}
		return c.GetID(), nil
	case int64:
		return c, nil
	}
	return 0, fmt.Errorf("failed to get comment ID from '%v'", comment)
}

// HideClassifier values correspond to GitHub's MinimizeComment classifier enum.
const (
	HideClassifierAbuse     = "ABUSE"
	HideClassifierDuplicate = "DUPLICATE"
	HideClassifierOffTopic  = "OFF_TOPIC"
	HideClassifierOutdated  = "OUTDATED"
	HideClassifierResolved  = "RESOLVED"
	HideClassifierSpam      = "SPAM"
)

// HideClassifiers is the list of all valid hide classifier values.
var HideClassifiers = []string{
	HideClassifierAbuse,
	HideClassifierDuplicate,
	HideClassifierOffTopic,
	HideClassifierOutdated,
	HideClassifierResolved,
	HideClassifierSpam,
}

// GetCommentNodeID returns the GraphQL node ID of a comment.
func GetCommentNodeID(comment any) (string, error) {
	switch c := comment.(type) {
	case *github.IssueComment:
		return c.GetNodeID(), nil
	case *github.PullRequestComment:
		return c.GetNodeID(), nil
	case *CopilotAttributedPullRequestComment:
		if c == nil {
			return "", nil
		}
		return c.GetNodeID(), nil
	case string:
		return c, nil
	}
	return "", fmt.Errorf("failed to get comment node ID from '%v'", comment)
}

// HideComment minimizes (hides) a comment using the GraphQL minimizeComment mutation.
// classifier must be one of: ABUSE, DUPLICATE, OFF_TOPIC, OUTDATED, RESOLVED, SPAM.
func HideComment(ctx context.Context, g *GitHubClient, comment any, classifier string) error {
	nodeID, err := GetCommentNodeID(comment)
	if err != nil {
		return fmt.Errorf("failed to get comment node ID from '%v': %w", comment, err)
	}
	return g.MinimizeComment(ctx, nodeID, classifier)
}

// SearchIssues searches issues in a repository
func SearchIssues(ctx context.Context, g *GitHubClient, repo repository.Repository, query string) ([]*github.Issue, error) {
	searchQuery := fmt.Sprintf("repo:%s/%s %s", repo.Owner, repo.Name, query)
	issues, err := g.SearchIssues(ctx, searchQuery)
	if err != nil {
		return nil, err
	}
	return issues, nil
}

// ListRepositoryIssues lists issues in the repository.
// state filters issues by state: "open", "closed", or "all".
// When includePRs is false, pull requests are excluded from the result.
func ListRepositoryIssues(ctx context.Context, g *GitHubClient, repo repository.Repository, state string, includePRs bool) ([]*github.Issue, error) {
	issues, err := g.ListRepositoryIssues(ctx, repo.Owner, repo.Name, state, includePRs)
	if err != nil {
		return nil, fmt.Errorf("failed to list issues in repository '%s/%s': %w", repo.Owner, repo.Name, err)
	}
	return issues, nil
}

// ListAllRepositoryIssueCommentsOptions configures bounded retrieval of issue comments.
// Zero values mean no limit.
type ListAllRepositoryIssueCommentsOptions struct {
	MaxIssues   int
	MaxComments int
}

// ListAllRepositoryIssueCommentsWithOptions lists issue comments with optional limits.
// This helper bounds downstream comment retrieval and memory growth for the returned data.
func ListAllRepositoryIssueCommentsWithOptions(ctx context.Context, g *GitHubClient, repo repository.Repository, state string, includePRs bool, opts ListAllRepositoryIssueCommentsOptions) ([]*github.IssueComment, error) {
	issues, err := ListRepositoryIssues(ctx, g, repo, state, includePRs)
	if err != nil {
		return nil, err
	}
	if opts.MaxIssues > 0 && len(issues) > opts.MaxIssues {
		issues = issues[:opts.MaxIssues]
	}

	var allComments []*github.IssueComment
	for _, issue := range issues {
		comments, err := ListIssueComments(ctx, g, repo, issue.GetNumber())
		if err != nil {
			return nil, fmt.Errorf("failed to list comments for %s/%s issue #%d: %w", repo.Owner, repo.Name, issue.GetNumber(), err)
		}

		if opts.MaxComments > 0 {
			remaining := opts.MaxComments - len(allComments)
			if remaining <= 0 {
				break
			}
			if len(comments) > remaining {
				comments = comments[:remaining]
			}
		}

		allComments = append(allComments, comments...)

		if opts.MaxComments > 0 && len(allComments) >= opts.MaxComments {
			break
		}
	}
	return allComments, nil
}

// ListAllRepositoryIssueComments lists all comments from issues in the repository.
// state filters issues by state: "open", "closed", or "all".
// When includePRs is true, issue comments on pull requests are also included.
// This may be expensive for repositories with many issues or comments because it
// performs one additional API call per issue and accumulates all comments in memory.
func ListAllRepositoryIssueComments(ctx context.Context, g *GitHubClient, repo repository.Repository, state string, includePRs bool) ([]*github.IssueComment, error) {
	return ListAllRepositoryIssueCommentsWithOptions(ctx, g, repo, state, includePRs, ListAllRepositoryIssueCommentsOptions{})
}
