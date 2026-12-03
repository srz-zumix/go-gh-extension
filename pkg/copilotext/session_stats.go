package copilotext

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/srz-zumix/go-gh-extension/pkg/gitutil"
)

// SessionScope restricts which sessions CollectPermissionStats considers. Both fields
// empty means every session is in scope.
type SessionScope struct {
	// ExactCWD, when non-empty, matches only sessions whose recorded working directory
	// is exactly this path.
	ExactCWD string
	// UnderDir, when non-empty, matches sessions whose recorded working directory is
	// this path or a descendant of it.
	UnderDir string
}

func (f *permissionFilters) matchesResult(result string) bool {
	return len(f.results) == 0 || f.results[result]
}

// normalizePath resolves path to an absolute, symlink-free form so that scope comparisons
// are not fooled by relative paths or OS symlinks (e.g. macOS's /tmp -> /private/tmp).
// It falls back to the cleaned absolute path when the path does not exist yet.
func normalizePath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to resolve absolute path for %q: %w", path, err)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved, nil
	}
	return abs, nil
}

// ResolveSessionScope turns the --all/--cwd/--worktree command-line flags into a
// SessionScope. Exactly one of all, cwd, or worktree is expected to be set by the caller
// (the command enforces this via mutually exclusive flags); when none are set, worktree
// defaults to the current directory.
//
// worktree is resolved to its git worktree root via `git rev-parse --show-toplevel`. When
// worktree is not inside a git working tree, ResolveSessionScope falls back to treating it
// as an exact cwd match instead of failing, since a non-repo directory has no "worktree" to
// scope by.
func ResolveSessionScope(ctx context.Context, all bool, cwd string, worktree string) (SessionScope, error) {
	if all {
		return SessionScope{}, nil
	}
	if cwd != "" {
		normalized, err := normalizePath(cwd)
		if err != nil {
			return SessionScope{}, err
		}
		return SessionScope{ExactCWD: normalized}, nil
	}

	dir := worktree
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return SessionScope{}, fmt.Errorf("failed to determine current directory: %w", err)
		}
		dir = wd
	}

	top, err := gitutil.ClientForDir(dir).ToplevelDir(ctx)
	if err != nil {
		normalized, err := normalizePath(dir)
		if err != nil {
			return SessionScope{}, err
		}
		return SessionScope{ExactCWD: normalized}, nil
	}
	normalized, err := normalizePath(top)
	if err != nil {
		return SessionScope{}, err
	}
	return SessionScope{UnderDir: normalized}, nil
}

// matches reports whether cwd (a session's recorded working directory) falls within scope.
// An empty scope matches every cwd.
func (scope SessionScope) matches(cwd string) bool {
	if scope.ExactCWD == "" && scope.UnderDir == "" {
		return true
	}
	if cwd == "" {
		return false
	}
	normalized, err := normalizePath(cwd)
	if err != nil {
		return false
	}
	if scope.ExactCWD != "" {
		return normalized == scope.ExactCWD
	}
	if normalized == scope.UnderDir {
		return true
	}
	rel, err := filepath.Rel(scope.UnderDir, normalized)
	if err != nil {
		return false
	}
	return rel != ".." && !hasParentPrefix(rel)
}

// hasParentPrefix reports whether rel escapes its base via a leading "../" segment.
func hasParentPrefix(rel string) bool {
	return len(rel) >= 3 && rel[:3] == ".."+string(filepath.Separator)
}

// PermissionStatsOptions configures CollectPermissionStats.
type PermissionStatsOptions struct {
	// Root overrides the session-state directory to scan. Empty uses the default
	// (COPILOT_HOME or ~/.copilot)/session-state.
	Root string
	// Since and Until, when non-zero, restrict counted requests to
	// Since <= RequestedAt < Until.
	Since, Until time.Time
	// Scope restricts which sessions are considered.
	Scope SessionScope
	// SessionID, when non-empty, restricts to a single session by ID.
	SessionID string
	// Operations, when non-empty, restricts to requests classified as any of these
	// values ("read" or "write"). A request is "read" when its Kind is "read", or when
	// its Kind is "shell" and every command is read-only; otherwise it is "write".
	Operations []string
	// AgentMode, when non-empty, restricts to requests whose recorded agent mode
	// exactly matches any of these values. Missing or invalid modes are "unknown".
	AgentMode []string
	// PermissionMode, when non-empty, restricts to requests whose recorded permission
	// mode exactly matches any of these values. Missing or invalid modes are "unknown".
	PermissionMode []string
	// Results, when non-empty, restricts to requests whose recorded result exactly
	// matches any of these values.
	Results []string
	// CommandAccess, when non-empty, restricts to requests containing a command whose
	// read-only classification matches any of these values ("read-only" or "read-write").
	CommandAccess []string
	// UsageByAgentMode, when true and AgentMode is non-empty, restricts the session usage
	// aggregates to sessions with at least one in-window permission request whose recorded
	// agent mode matches AgentMode. Usage records carry no agent mode, so every usage record
	// of a matching session is counted. Other permission filters never affect usage.
	UsageByAgentMode bool
	// IncludeDailyUsage exports usage grouped by local date.
	IncludeDailyUsage bool
	// Kind, when non-empty, restricts to requests whose Kind matches any of these exact
	// values (e.g. "shell", "read", "write").
	Kind []string
	// DecisionSource, when non-empty, restricts to records whose DecisionSource matches
	// any of these exact values (e.g. DecisionSourceHumanResponse, DecisionSourceUnknown).
	DecisionSource []string
	// Command, when non-empty, restricts to requests that include any of these exact
	// command identifiers.
	Command []string
	// Path, when non-empty, restricts to requests with at least one recorded path
	// matching any of these regular expressions (a plain substring is also a valid,
	// unanchored regular expression).
	Path []string
	// URL, when non-empty, restricts to requests with at least one recorded URL matching
	// any of these regular expressions (a plain substring is also a valid, unanchored
	// regular expression).
	URL []string
	// Sandbox, when non-empty, restricts permission requests and sandbox execution
	// statistics to tool executions whose sandbox state matches any of these values
	// (SandboxApplied, SandboxNotApplied, or SandboxUnknown). Usage is never affected.
	Sandbox []string
	// Top, when > 0, keeps only the top N entries (by Total, then Key) of each axis.
	// 0 keeps every entry.
	Top int
}

// EnableDailyUsage requests untruncated daily usage metrics.
func (opts *PermissionStatsOptions) EnableDailyUsage() {
	opts.IncludeDailyUsage = true
}

// Count is one entry of a PermissionStats axis: a key (e.g. a command identifier) and the
// number of requests observed for it, broken down by result.
type Count struct {
	Key                 string
	Total               int
	Approved            int
	Denied              int
	ApprovedForLocation int
	Unresolved          int
}

// UsageCount is one entry of a PermissionStats usage axis: a key and its aggregated
// recorded session usage totals.
// Key is a working directory, model name, or agent role for the corresponding usage axis.
type UsageCount struct {
	Key              string
	Sessions         int
	Requests         int
	PremiumRequests  float64
	AIU              float64
	InputTokens      int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	OutputTokens     int64
	APIDurationMs    float64
}

// PermissionStats summarizes the permission requests and session usage collected by
// CollectPermissionStats.
type PermissionStats struct {
	Sessions int
	Requests int
	Since    time.Time
	Until    time.Time
	Scope    SessionScope

	ByResult         []Count
	ByDecisionSource []Count
	ByKind           []Count
	ByReadOnly       []Count
	ByCommand        []Count
	ByPath           []Count
	ByURL            []Count
	ByCWD            []Count
	// ByAgentMode groups requests by recorded mode, or "unknown" when unavailable.
	ByAgentMode []Count
	// ByPermissionMode groups requests by recorded permission mode, or "unknown".
	ByPermissionMode []Count
	// BySandbox groups requests by the sandbox state of their tool execution.
	BySandbox []Count

	// UsageSessions counts sessions with any recorded usage, including active sessions.
	UsageSessions           int
	UsageIncompleteSessions int
	UsageRequests           int
	UsagePremiumRequests    float64
	UsageAIU                float64
	UsageInputTokens        int64
	UsageCacheReadTokens    int64
	UsageCacheWriteTokens   int64
	UsageOutputTokens       int64
	UsageAPIDurationMs      float64
	DailyUsage              *SessionDailyUsage `json:",omitempty"`
	ByCWDUsage              []UsageCount
	ByModelUsage            []UsageCount
	ByRoleUsage             []UsageCount
	AskUser                 *AskUserStats
	PermissionWait          *PermissionWaitStats
	// Sandbox summarizes completed tool executions by sandbox state. Session scope,
	// time bounds (by completion time), and the Sandbox filter apply; other permission
	// filters do not.
	Sandbox *SandboxStats
}

// counter accumulates Count entries keyed by an arbitrary string, preserving first-seen
// order until the final sort.
type counter struct {
	order []string
	byKey map[string]*Count
}

func newCounter() *counter {
	return &counter{byKey: make(map[string]*Count)}
}

func (c *counter) add(key, result string) {
	entry, ok := c.byKey[key]
	if !ok {
		entry = &Count{Key: key}
		c.byKey[key] = entry
		c.order = append(c.order, key)
	}
	entry.Total++
	// The CLI records outcome variants such as
	// "denied-no-approval-rule-and-could-not-request-from-user"; classify any hyphenated
	// "approved-"/"denied-" variant with its base outcome so real denials are not mistaken
	// for unresolved requests. "approved-for-location" keeps its own dedicated tally and is
	// therefore matched before the generic "approved" case.
	switch {
	case result == PermissionApprovedForLocation:
		entry.ApprovedForLocation++
	case result == PermissionApproved || strings.HasPrefix(result, PermissionApproved+"-"):
		entry.Approved++
	case result == PermissionDenied || strings.HasPrefix(result, PermissionDenied+"-"):
		entry.Denied++
	default:
		entry.Unresolved++
	}
}

// finish returns the accumulated counts sorted by Total descending, then Key ascending,
// truncated to the top entries when top > 0.
func (c *counter) finish(top int) []Count {
	counts := make([]Count, 0, len(c.order))
	for _, key := range c.order {
		counts = append(counts, *c.byKey[key])
	}
	sort.Slice(counts, func(i, j int) bool {
		if counts[i].Total != counts[j].Total {
			return counts[i].Total > counts[j].Total
		}
		return counts[i].Key < counts[j].Key
	})
	if top > 0 && len(counts) > top {
		counts = counts[:top]
	}
	return counts
}

// usageCounter accumulates UsageCount entries keyed by an arbitrary string (e.g. a
// session's CWD), preserving first-seen order until the final sort.
type usageCounter struct {
	order []string
	byKey map[string]*UsageCount
}

func newUsageCounter() *usageCounter {
	return &usageCounter{byKey: make(map[string]*UsageCount)}
}

func (c *usageCounter) add(key string, u SessionUsage) {
	entry, ok := c.byKey[key]
	if !ok {
		entry = &UsageCount{Key: key}
		c.byKey[key] = entry
		c.order = append(c.order, key)
	}
	entry.Sessions++
	entry.Requests += u.Requests
	entry.PremiumRequests += u.PremiumRequests
	entry.AIU += u.AIU
	entry.InputTokens += u.InputTokens
	entry.CacheReadTokens += u.CacheReadTokens
	entry.CacheWriteTokens += u.CacheWriteTokens
	entry.OutputTokens += u.OutputTokens
	entry.APIDurationMs += u.APIDurationMs
}

// finish returns the accumulated usage counts sorted by AIU descending, then Key
// ascending, truncated to the top entries when top > 0.
func (c *usageCounter) finish(top int) []UsageCount {
	counts := make([]UsageCount, 0, len(c.order))
	for _, key := range c.order {
		counts = append(counts, *c.byKey[key])
	}
	sort.Slice(counts, func(i, j int) bool {
		if counts[i].AIU != counts[j].AIU {
			return counts[i].AIU > counts[j].AIU
		}
		return counts[i].Key < counts[j].Key
	})
	if top > 0 && len(counts) > top {
		counts = counts[:top]
	}
	return counts
}

// CollectPermissionStats scans the Copilot CLI session-state directory and aggregates
// permission requests and session usage into a PermissionStats, applying opts' filters.
func CollectPermissionStats(opts PermissionStatsOptions) (*PermissionStats, error) {
	root := opts.Root
	if root == "" {
		r, err := sessionStateRoot()
		if err != nil {
			return nil, err
		}
		root = r
	}

	sessions, err := ListSessions(root)
	if err != nil {
		return nil, err
	}

	filters, err := newPermissionFilters(opts)
	if err != nil {
		return nil, err
	}

	byResult := newCounter()
	byDecisionSource := newCounter()
	byAgentMode := newCounter()
	byPermissionMode := newCounter()
	bySandbox := newCounter()
	sandboxByTool := newSandboxCounter()
	byKind := newCounter()
	byReadOnly := newCounter()
	byCommand := newCounter()
	byPath := newCounter()
	byURL := newCounter()
	byCWD := newCounter()
	byCWDUsage := newUsageCounter()
	byModelUsage := newUsageCounter()
	byRoleUsage := newUsageCounter()

	stats := &PermissionStats{
		Since: opts.Since, Until: opts.Until, Scope: opts.Scope,
		AskUser: &AskUserStats{}, PermissionWait: &PermissionWaitStats{}, Sandbox: &SandboxStats{},
	}
	var daily *sessionDailyCollector
	if opts.IncludeDailyUsage {
		daily = newSessionDailyCollector()
	}

	for _, s := range sessions {
		if opts.SessionID != "" && s.ID != opts.SessionID {
			continue
		}
		if !opts.Scope.matches(s.CWD) {
			continue
		}

		// Usage is aggregated independently of the permission requests below: a session
		// with no permission requests (e.g. one that only ran read-only tools with no
		// approval rules) still has a usage total worth reporting.
		activity, err := readSessionActivity(s, opts.Since, opts.Until, opts.IncludeDailyUsage)
		if err != nil {
			return nil, fmt.Errorf("failed to read events for session %q: %w", s.ID, err)
		}
		records, usage, found := activity.permissions, activity.usage, activity.usageFound
		questionSession := false
		for _, rec := range activity.questions {
			if (!opts.Since.IsZero() && rec.startedAt.Before(opts.Since)) ||
				(!opts.Until.IsZero() && !rec.startedAt.Before(opts.Until)) {
				continue
			}
			stats.AskUser.add(rec)
			questionSession = true
		}
		if questionSession {
			stats.AskUser.Sessions++
		}
		sandboxSession := false
		for _, exec := range activity.executions {
			if (!opts.Since.IsZero() && exec.completedAt.Before(opts.Since)) ||
				(!opts.Until.IsZero() && !exec.completedAt.Before(opts.Until)) {
				continue
			}
			if !filters.matchesSandbox(exec.state) {
				continue
			}
			stats.Sandbox.add(exec.tool, exec.state, exec.optOut, sandboxByTool)
			sandboxSession = true
		}
		if sandboxSession {
			stats.Sandbox.Sessions++
		}
		if found && opts.UsageByAgentMode && !filters.hasAgentModeRequest(records, opts.Since, opts.Until) {
			found = false
		}
		if found {
			if daily != nil {
				daily.add(activity.usageCollector, opts.Since, opts.Until)
			}
			stats.UsageSessions++
			if usage.Incomplete {
				stats.UsageIncompleteSessions++
			}

			stats.UsageRequests += usage.Requests
			stats.UsagePremiumRequests += usage.PremiumRequests
			stats.UsageAIU += usage.AIU
			stats.UsageInputTokens += usage.InputTokens
			stats.UsageCacheReadTokens += usage.CacheReadTokens
			stats.UsageCacheWriteTokens += usage.CacheWriteTokens
			stats.UsageOutputTokens += usage.OutputTokens
			stats.UsageAPIDurationMs += usage.APIDurationMs
			byCWDUsage.add(s.CWD, usage)
			for model, modelUsage := range usage.Models {
				byModelUsage.add(model, modelUsage)
			}
			for role, roleUsage := range usage.Roles {
				byRoleUsage.add(role, roleUsage)
			}
		}

		if len(records) == 0 {
			continue
		}

		sessionCounted := false
		for _, rec := range records {
			if !opts.Since.IsZero() && rec.Request.RequestedAt.Before(opts.Since) {
				continue
			}
			if !opts.Until.IsZero() && !rec.Request.RequestedAt.Before(opts.Until) {
				continue
			}
			if !filters.matches(rec.Request) || !filters.matchesResult(rec.Result) {
				continue
			}
			if !filters.matchesDecisionSource(rec.DecisionSource) {
				continue
			}
			if !filters.matchesSandbox(rec.Sandbox) {
				continue
			}

			sessionCounted = true
			stats.Requests++
			stats.PermissionWait.add(rec)

			byResult.add(rec.Result, rec.Result)
			byDecisionSource.add(rec.DecisionSource, rec.Result)
			byAgentMode.add(recordedModeKey(rec.Request.AgentMode), rec.Result)
			byPermissionMode.add(recordedModeKey(rec.Request.PermissionMode), rec.Result)
			bySandbox.add(sandboxKey(rec.Sandbox), rec.Result)
			byKind.add(rec.Request.Kind, rec.Result)
			byCWD.add(s.CWD, rec.Result)

			seenCommand := make(map[string]bool)
			seenReadOnly := make(map[bool]bool)
			for _, cmd := range rec.Request.Commands {
				if !seenCommand[cmd.Identifier] {
					seenCommand[cmd.Identifier] = true
					byCommand.add(cmd.Identifier, rec.Result)
				}
				if !seenReadOnly[cmd.ReadOnly] {
					seenReadOnly[cmd.ReadOnly] = true
					byReadOnly.add(readOnlyKey(cmd.ReadOnly), rec.Result)
				}
			}

			seenPath := make(map[string]bool)
			for _, p := range rec.Request.Paths {
				if !seenPath[p] {
					seenPath[p] = true
					byPath.add(p, rec.Result)
				}
			}

			seenURL := make(map[string]bool)
			for _, u := range rec.Request.URLs {
				if !seenURL[u] {
					seenURL[u] = true
					byURL.add(u, rec.Result)
				}
			}
		}

		if sessionCounted {
			stats.Sessions++
		}
	}

	if daily != nil {
		stats.DailyUsage = daily.finish()
	}
	stats.ByResult = byResult.finish(opts.Top)
	stats.ByDecisionSource = byDecisionSource.finish(opts.Top)
	stats.ByAgentMode = byAgentMode.finish(opts.Top)
	stats.ByPermissionMode = byPermissionMode.finish(opts.Top)
	stats.BySandbox = bySandbox.finish(opts.Top)
	stats.Sandbox.ByTool = sandboxByTool.finish(opts.Top)
	stats.ByKind = byKind.finish(opts.Top)
	stats.ByReadOnly = byReadOnly.finish(opts.Top)
	stats.ByCommand = byCommand.finish(opts.Top)
	stats.ByPath = byPath.finish(opts.Top)
	stats.ByURL = byURL.finish(opts.Top)
	stats.ByCWD = byCWD.finish(opts.Top)
	stats.ByCWDUsage = byCWDUsage.finish(opts.Top)
	stats.ByModelUsage = byModelUsage.finish(opts.Top)
	stats.ByRoleUsage = byRoleUsage.finish(0)

	return stats, nil
}

// permissionFilters is the compiled form of the permission filters, built once
// per CollectPermissionStats call so regular expressions are not recompiled per record.
type permissionFilters struct {
	operations      map[string]bool
	agentModes      map[string]bool
	permissionModes map[string]bool
	results         map[string]bool
	commandAccess   map[string]bool
	kinds           map[string]bool
	decisionSources map[string]bool
	commands        map[string]bool
	sandbox         map[string]bool
	paths           []*regexp.Regexp
	urls            []*regexp.Regexp
}

// newPermissionFilters compiles and validates opts' filters.
func newPermissionFilters(opts PermissionStatsOptions) (*permissionFilters, error) {
	f := &permissionFilters{}

	if len(opts.Operations) > 0 {
		f.operations = make(map[string]bool, len(opts.Operations))
		for _, op := range opts.Operations {
			if op != "read" && op != "write" {
				return nil, fmt.Errorf("invalid operation %q: want %q or %q", op, "read", "write")
			}
			f.operations[op] = true
		}
	}
	var err error
	if f.agentModes, err = newModeFilter("agent", opts.AgentMode); err != nil {
		return nil, err
	}
	if f.permissionModes, err = newModeFilter("permission", opts.PermissionMode); err != nil {
		return nil, err
	}
	if len(opts.Results) > 0 {
		for _, result := range opts.Results {
			if result == "" {
				return nil, fmt.Errorf("invalid result %q: value must not be empty", result)
			}
		}
		f.results = toSet(opts.Results)
	}
	if len(opts.CommandAccess) > 0 {
		f.commandAccess = make(map[string]bool, len(opts.CommandAccess))
		for _, access := range opts.CommandAccess {
			if access != "read-only" && access != "read-write" {
				return nil, fmt.Errorf("invalid command access %q: want %q or %q", access, "read-only", "read-write")
			}
			f.commandAccess[access] = true
		}
	}
	if len(opts.Kind) > 0 {
		f.kinds = toSet(opts.Kind)
	}
	if len(opts.DecisionSource) > 0 {
		f.decisionSources = toSet(opts.DecisionSource)
	}
	if len(opts.Command) > 0 {
		f.commands = toSet(opts.Command)
	}
	sandbox, err := newSandboxFilter(opts.Sandbox)
	if err != nil {
		return nil, err
	}
	f.sandbox = sandbox
	for _, p := range opts.Path {
		re, err := regexp.Compile(p)
		if err != nil {
			return nil, fmt.Errorf("invalid path pattern %q: %w", p, err)
		}
		f.paths = append(f.paths, re)
	}
	for _, u := range opts.URL {
		re, err := regexp.Compile(u)
		if err != nil {
			return nil, fmt.Errorf("invalid url pattern %q: %w", u, err)
		}
		f.urls = append(f.urls, re)
	}

	return f, nil
}

// toSet turns values into a set for O(1) membership checks.
func toSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, v := range values {
		set[v] = true
	}
	return set
}

func newModeFilter(name string, modes []string) (map[string]bool, error) {
	for _, mode := range modes {
		if mode == "" {
			return nil, fmt.Errorf("invalid %s mode %q: use %q for missing modes", name, mode, "unknown")
		}
	}
	return toSet(modes), nil
}

func recordedModeKey(mode string) string {
	if mode == "" {
		return "unknown"
	}
	return mode
}

// matches reports whether req satisfies all configured filters. A filter with no values
// always matches.
func (f *permissionFilters) matches(req PermissionRequest) bool {
	if len(f.operations) > 0 {
		op := "write"
		if requestIsReadOnly(req) {
			op = "read"
		}
		if !f.operations[op] {
			return false
		}
	}
	if !f.matchesAgentMode(req.AgentMode) {
		return false
	}
	if len(f.permissionModes) > 0 && !f.permissionModes[recordedModeKey(req.PermissionMode)] {
		return false
	}
	if len(f.commandAccess) > 0 {
		matched := false
		for _, command := range req.Commands {
			if f.commandAccess[readOnlyKey(command.ReadOnly)] {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if len(f.kinds) > 0 && !f.kinds[req.Kind] {
		return false
	}
	if len(f.commands) > 0 && !hasAnyCommand(req, f.commands) {
		return false
	}
	if len(f.paths) > 0 && !anyMatches(f.paths, req.Paths) {
		return false
	}
	if len(f.urls) > 0 && !anyMatches(f.urls, req.URLs) {
		return false
	}
	return true
}

// matchesAgentMode reports whether mode satisfies the configured agent mode filter.
// A filter with no values always matches.
func (f *permissionFilters) matchesAgentMode(mode string) bool {
	return len(f.agentModes) == 0 || f.agentModes[recordedModeKey(mode)]
}

// hasAgentModeRequest reports whether records include a request within [since, until)
// whose agent mode satisfies the agent mode filter. It always reports true when no
// agent mode filter is configured.
func (f *permissionFilters) hasAgentModeRequest(records []PermissionRecord, since, until time.Time) bool {
	if len(f.agentModes) == 0 {
		return true
	}
	for _, rec := range records {
		if !since.IsZero() && rec.Request.RequestedAt.Before(since) {
			continue
		}
		if !until.IsZero() && !rec.Request.RequestedAt.Before(until) {
			continue
		}
		if f.matchesAgentMode(rec.Request.AgentMode) {
			return true
		}
	}
	return false
}

// matchesDecisionSource reports whether decisionSource satisfies the configured
// --decision-source filter. A filter with no values always matches.
func (f *permissionFilters) matchesDecisionSource(decisionSource string) bool {
	if len(f.decisionSources) == 0 {
		return true
	}
	return f.decisionSources[decisionSource]
}

// matchesSandbox reports whether state satisfies the configured sandbox filter. A filter
// with no values always matches.
func (f *permissionFilters) matchesSandbox(state string) bool {
	return len(f.sandbox) == 0 || f.sandbox[sandboxKey(state)]
}

// requestIsReadOnly reports whether req involves no mutation: its Kind is "read", or its
// Kind is "shell" and every command is read-only.
func requestIsReadOnly(req PermissionRequest) bool {
	switch req.Kind {
	case "read":
		return true
	case "shell":
		for _, c := range req.Commands {
			if !c.ReadOnly {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// hasAnyCommand reports whether req includes a command whose identifier is in identifiers.
func hasAnyCommand(req PermissionRequest, identifiers map[string]bool) bool {
	for _, c := range req.Commands {
		if identifiers[c.Identifier] {
			return true
		}
	}
	return false
}

// anyMatches reports whether any of values matches any of patterns.
func anyMatches(patterns []*regexp.Regexp, values []string) bool {
	for _, v := range values {
		for _, re := range patterns {
			if re.MatchString(v) {
				return true
			}
		}
	}
	return false
}

// readOnlyKey renders a command's ReadOnly flag as a stable axis key.
func readOnlyKey(readOnly bool) string {
	if readOnly {
		return "read-only"
	}
	return "read-write"
}
