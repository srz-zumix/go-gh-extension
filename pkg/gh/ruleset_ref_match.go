package gh

import (
	"fmt"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/google/go-github/v93/github"
)

type rulesetRefPattern struct {
	special  string
	segments []string
	fullRef  bool
	// ambiguous is set when the first segment is a wildcard pattern that
	// matches "refs" (e.g. "r*"). Such patterns are tried both as full refs
	// and as branch-relative patterns.
	ambiguous bool
}

// MatchRulesetBranchRefName matches branch conditions using GitHub's pathname
// fnmatch semantics. It returns an error for unsupported or malformed patterns.
func MatchRulesetBranchRefName(branch, defaultBranch string, condition *github.RepositoryRulesetRefConditionParameters) (bool, error) {
	if condition == nil {
		return false, fmt.Errorf("ruleset ref condition is missing")
	}
	if branch == "" {
		return false, fmt.Errorf("branch name is empty")
	}

	included, excluded := false, false
	for _, group := range []struct {
		patterns []string
		matched  *bool
	}{
		{condition.Include, &included},
		{condition.Exclude, &excluded},
	} {
		for _, pattern := range group.patterns {
			compiled, err := compileRulesetRefPattern(pattern)
			if err != nil {
				return false, fmt.Errorf("invalid ref pattern %q: %w", pattern, err)
			}
			matched, err := compiled.match(branch, defaultBranch)
			if err != nil {
				return false, fmt.Errorf("match ref pattern %q: %w", pattern, err)
			}
			*group.matched = *group.matched || matched
		}
	}
	return included && !excluded, nil
}

func compileRulesetRefPattern(pattern string) (rulesetRefPattern, error) {
	switch pattern {
	case "~ALL", "~DEFAULT_BRANCH":
		return rulesetRefPattern{special: pattern}, nil
	}
	if strings.HasPrefix(pattern, "~") {
		return rulesetRefPattern{}, fmt.Errorf("unsupported special ref")
	}
	if !utf8.ValidString(pattern) {
		return rulesetRefPattern{}, fmt.Errorf("pattern is not valid UTF-8")
	}

	var segments []string
	var current strings.Builder
	for i := 0; i < len(pattern); {
		switch pattern[i] {
		case '\\':
			if i+1 == len(pattern) {
				return rulesetRefPattern{}, fmt.Errorf("trailing backslash")
			}
			if pattern[i+1] == '/' {
				segment := current.String()
				if segment == "**" {
					// An escaped separator does not make "**" recursive.
					segment = "*"
				}
				segments = append(segments, segment)
				current.Reset()
			} else {
				current.WriteByte('\\')
				current.WriteByte(pattern[i+1])
			}
			i += 2
		case '/':
			segments = append(segments, current.String())
			current.Reset()
			i++
		case '[':
			end := i + 1
			for end < len(pattern) && pattern[end] != ']' {
				if pattern[end] == '\\' {
					end++
				}
				end++
			}
			if end >= len(pattern) {
				return rulesetRefPattern{}, fmt.Errorf("unterminated character class")
			}
			class, err := normalizeRulesetClass(pattern[i+1 : end])
			if err != nil {
				return rulesetRefPattern{}, err
			}
			current.WriteString(class)
			i = end + 1
		default:
			current.WriteByte(pattern[i])
			i++
		}
	}
	segments = append(segments, current.String())
	for _, segment := range segments {
		if _, err := path.Match(segment, ""); err != nil {
			return rulesetRefPattern{}, err
		}
	}
	fullRef := len(segments) > 1 && isRulesetRefsSegment(segments[0])
	return rulesetRefPattern{segments: segments, fullRef: fullRef, ambiguous: fullRef && rulesetSegmentMatchesOtherThanRefs(segments[0])}, nil
}

// isRulesetRefsSegment reports whether segment matches the "refs" namespace.
// Segments consisting only of wildcards ("*", "?") are treated as branch
// name patterns rather than ref namespace patterns.
func isRulesetRefsSegment(segment string) bool {
	if strings.Trim(segment, "*?") == "" {
		return false
	}
	matched, err := path.Match(segment, "refs")
	return err == nil && matched
}

// rulesetSegmentMatchesOtherThanRefs reports whether a segment that matches
// "refs" can also match some other name. Equivalent spellings of the literal
// namespace (e.g. "r\efs", "[r]efs") are not ambiguous.
func rulesetSegmentMatchesOtherThanRefs(segment string) bool {
	const refs = "refs"
	pos := 0
	for i := 0; i < len(segment); {
		switch segment[i] {
		case '*', '?':
			return true
		case '\\':
			i += 2
			pos++
		case '[':
			end := i + 1
			for end < len(segment) && segment[end] != ']' {
				if segment[end] == '\\' {
					end++
				}
				end++
			}
			class := segment[i : end+1]
			if pos >= len(refs) {
				return true
			}
			candidates := []rune{'\u00e9', '\u3042'}
			for r := rune(0x20); r < 0x7f; r++ {
				candidates = append(candidates, r)
			}
			// Probe every literal and range boundary in the class (and their
			// neighbours) so non-ASCII alternatives such as "[rβ]" are detected.
			for _, r := range class {
				candidates = append(candidates, r, r-1, r+1)
			}
			for _, r := range candidates {
				if r == rune(refs[pos]) || r == '/' {
					continue
				}
				if matched, _ := path.Match(class, string(r)); matched {
					return true
				}
			}
			i = end + 1
			pos++
		default:
			i++
			pos++
		}
	}
	return false
}

func normalizeRulesetClass(class string) (string, error) {
	if class == "" {
		return "", fmt.Errorf("empty character class")
	}
	negated := strings.HasPrefix(class, "!") || strings.HasPrefix(class, "^")
	if negated {
		class = class[1:]
		if class == "" {
			return "?", nil
		}
	}

	type classRune struct {
		value   rune
		escaped bool
	}
	runes := []rune(class)
	var chars []classRune
	for i := 0; i < len(runes); i++ {
		if runes[i] == '\\' {
			i++
			if i == len(runes) {
				return "", fmt.Errorf("trailing backslash in character class")
			}
			chars = append(chars, classRune{value: runes[i], escaped: true})
		} else {
			chars = append(chars, classRune{value: runes[i]})
		}
	}
	var result strings.Builder
	result.WriteByte('[')
	if negated {
		result.WriteByte('^')
	}
	for i := 0; i < len(chars); {
		lo := chars[i].value
		if i+2 < len(chars) && chars[i+1].value == '-' && !chars[i+1].escaped {
			hi := chars[i+2].value
			writeRulesetClassRune(&result, lo)
			if lo <= hi {
				result.WriteByte('-')
			}
			writeRulesetClassRune(&result, hi)
			i += 3
			continue
		}
		writeRulesetClassRune(&result, lo)
		i++
	}
	result.WriteByte(']')
	return result.String(), nil
}

func writeRulesetClassRune(result *strings.Builder, r rune) {
	switch r {
	case '-', ']', '\\', '^':
		result.WriteByte('\\')
	}
	result.WriteRune(r)
}

func (p rulesetRefPattern) match(branch, defaultBranch string) (bool, error) {
	switch p.special {
	case "~ALL":
		return true, nil
	case "~DEFAULT_BRANCH":
		if defaultBranch == "" {
			return false, fmt.Errorf("default branch is missing")
		}
		return branch == defaultBranch, nil
	}
	if p.ambiguous {
		matched, err := p.matchName("refs/heads/" + branch)
		if err != nil || matched {
			return matched, err
		}
		return p.matchName(branch)
	}
	if p.fullRef {
		branch = "refs/heads/" + branch
	}
	return p.matchName(branch)
}

func (p rulesetRefPattern) matchName(branch string) (bool, error) {
	names := strings.Split(branch, "/")
	type position struct{ pattern, name int }
	memo := make(map[position]bool)
	seen := make(map[position]bool)
	var match func(int, int) (bool, error)
	match = func(patternIndex, nameIndex int) (bool, error) {
		pos := position{patternIndex, nameIndex}
		if seen[pos] {
			return memo[pos], nil
		}
		seen[pos] = true
		if patternIndex == len(p.segments) {
			memo[pos] = nameIndex == len(names)
			return memo[pos], nil
		}
		segment := p.segments[patternIndex]
		if segment == "**" && patternIndex+1 < len(p.segments) {
			zero, err := match(patternIndex+1, nameIndex)
			if err != nil || zero {
				memo[pos] = zero
				return zero, err
			}
			if nameIndex < len(names) && !strings.HasPrefix(names[nameIndex], ".") {
				more, err := match(patternIndex, nameIndex+1)
				memo[pos] = more
				return more, err
			}
			return false, nil
		}
		if nameIndex == len(names) || (strings.HasPrefix(names[nameIndex], ".") && !strings.HasPrefix(segment, ".")) {
			return false, nil
		}
		matched, err := path.Match(segment, names[nameIndex])
		if err != nil || !matched {
			return false, err
		}
		matched, err = match(patternIndex+1, nameIndex+1)
		memo[pos] = matched
		return matched, err
	}
	return match(0, 0)
}
