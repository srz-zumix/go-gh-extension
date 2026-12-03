package gh

import (
	"testing"

	"github.com/google/go-github/v93/github"
)

func TestMatchRulesetBranchRefName(t *testing.T) {
	tests := []struct {
		name          string
		branch        string
		defaultBranch string
		include       []string
		exclude       []string
		want          bool
	}{
		{"all", "feature/one", "main", []string{"~ALL"}, nil, true},
		{"default branch", "main", "main", []string{"~DEFAULT_BRANCH"}, nil, true},
		{"default branch excluded", "main", "main", []string{"~ALL"}, []string{"~DEFAULT_BRANCH"}, false},
		{"branch name resembling a full ref", "refs/heads/main", "main", []string{"refs/heads/refs/heads/main"}, nil, true},
		{"branch name is not a full ref", "refs/heads/main", "main", []string{"refs/heads/main"}, nil, false},
		{"escaped literal namespace is not ambiguous", "refs/heads/main", "main", []string{`r\efs/heads/main`}, nil, false},
		{"single char class namespace is not ambiguous", "refs/heads/main", "main", []string{"[r]efs/heads/main"}, nil, false},
		{"multi char class namespace is ambiguous", "refs/heads/main", "main", []string{"[rx]efs/heads/main"}, nil, true},
		{"escaped ref namespace", "main", "main", []string{`refs\/heads\/main`}, nil, true},
		{"escaped different namespace", "refs/tags/main", "main", []string{`refs\/tags\/main`}, nil, false},
		{"pattern in ref namespace", "main", "main", []string{"refs/*/main"}, nil, true},
		{"wildcard first segment is branch-relative", "release/stable", "main", []string{"r*/*"}, nil, true},
		{"wildcard first segment exclusion is branch-relative", "release/stable", "main", []string{"~ALL"}, []string{"r*/*"}, false},
		{"escaped slash after double star is not recursive", "feature/nested/main", "main", []string{`refs/heads/**\/main`}, nil, false},
		{"escaped slash after double star matches one level", "feature/main", "main", []string{`refs/heads/**\/main`}, nil, true},
		{"character class ref namespace", "main", "main", []string{"[r]efs/heads/main"}, nil, true},
		{"wildcard ref namespace", "main", "main", []string{"ref?/heads/main"}, nil, true},
		{"unicode class alternative ref namespace", "βefs/heads/main", "main", []string{"[rβ]efs/heads/main"}, nil, true},
		{"unicode range ref namespace", "βefs/heads/main", "main", []string{"[α-γr]efs/heads/main"}, nil, true},
		{"unicode class alternative exclusion", "βefs/heads/main", "main", []string{"~ALL"}, []string{"[rβ]efs/heads/main"}, false},
		{"patterned ref namespace exclusion", "main", "main", []string{"~ALL"}, []string{"[r]efs/heads/main"}, false},
		{"single star", "qa/one", "main", []string{"refs/heads/qa/*"}, nil, true},
		{"single star does not cross slash", "qa/one/two", "main", []string{"refs/heads/qa/*"}, nil, false},
		{"recursive zero levels", "qa/one", "main", []string{"refs/heads/qa/**/*"}, nil, true},
		{"recursive multiple levels", "qa/one/two", "main", []string{"refs/heads/qa/**/*"}, nil, true},
		{"terminal double star is not recursive", "qa/one/two", "main", []string{"qa/**"}, nil, false},
		{"multiple stars are not globstar", "qa/one/two", "main", []string{"qa/***/two"}, nil, true},
		{"multiple stars do not cross slash", "qa/one/two/three", "main", []string{"qa/***/three"}, nil, false},
		{"excluded recursive match", "qa/one/private", "main", []string{"~ALL"}, []string{"qa/**/private"}, false},
		{"negated class", "release/b", "main", []string{"release/[!a]"}, nil, true},
		{"negated class rejects", "release/a", "main", []string{"release/[!a]"}, nil, false},
		{"caret negated class", "release/b", "main", []string{"release/[^a]"}, nil, true},
		{"caret negated class rejects", "release/a", "main", []string{"release/[^a]"}, nil, false},
		{"caret negated exclusion", "release/b", "main", []string{"~ALL"}, []string{"release/[^a]"}, false},
		{"range", "release/b", "main", []string{"release/[a-c]"}, nil, true},
		{"literal dash in class", "release/-", "main", []string{"release/[a-]"}, nil, true},
		{"escaped dash in class", "release/-", "main", []string{`release/[a\-c]`}, nil, true},
		{"escaped dash is not a range", "release/b", "main", []string{`release/[a\-c]`}, nil, false},
		{"escaped closing bracket in class", "release/]", "main", []string{`release/[\]]`}, nil, true},
		{"slash inside class", "release/b", "main", []string{"release/[a/b]"}, nil, true},
		{"escaped literal", "release/a-b", "main", []string{`release/a\-b`}, nil, true},
		{"escaped separator", "release/nested", "main", []string{`release\/nested`}, nil, true},
		{"escaped unicode", "release/β", "main", []string{`release/\β`}, nil, true},
		{"nested class syntax follows Ruby", "release/a]", "main", []string{"release/[[:alpha:]]"}, nil, true},
		{"literal braces", "{a,b}", "main", []string{"{a,b}"}, nil, true},
		{"question matches unicode", "release/β", "main", []string{"release/?"}, nil, true},
		{"dot not matched by star", ".hidden", "main", []string{"*"}, nil, false},
		{"globstar does not consume hidden segment", "qa/.hidden/test", "main", []string{"qa/**/test"}, nil, false},
		{"other ref namespace", "refs/tags/example", "main", []string{"refs/tags/example"}, nil, false},
		{"no includes", "main", "main", nil, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			condition := &github.RepositoryRulesetRefConditionParameters{Include: tt.include, Exclude: tt.exclude}
			got, err := MatchRulesetBranchRefName(tt.branch, tt.defaultBranch, condition)
			if err != nil || got != tt.want {
				t.Fatalf("MatchRulesetBranchRefName() = %v, %v; want %v", got, err, tt.want)
			}
		})
	}
}

func TestMatchRulesetBranchRefNameErrors(t *testing.T) {
	tests := []struct {
		name          string
		branch        string
		defaultBranch string
		condition     *github.RepositoryRulesetRefConditionParameters
	}{
		{"missing condition", "main", "main", nil},
		{"empty branch", "", "main", &github.RepositoryRulesetRefConditionParameters{Include: []string{"~ALL"}}},
		{"missing default", "main", "", &github.RepositoryRulesetRefConditionParameters{Include: []string{"~DEFAULT_BRANCH"}}},
		{"unclosed class", "main", "main", &github.RepositoryRulesetRefConditionParameters{Include: []string{"["}}},
		{"trailing backslash", "main", "main", &github.RepositoryRulesetRefConditionParameters{Include: []string{`a\`}}},
		{"unknown special ref", "main", "main", &github.RepositoryRulesetRefConditionParameters{Include: []string{"~FUTURE"}}},
		{"invalid later pattern", "main", "main", &github.RepositoryRulesetRefConditionParameters{Include: []string{"~ALL", "["}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := MatchRulesetBranchRefName(tt.branch, tt.defaultBranch, tt.condition); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
