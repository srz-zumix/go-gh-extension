package client

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-github/v93/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListRepositoryBranchRules(t *testing.T) {
	var pages []string
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, "/repos/fixture-org/fixture-repo/rules/branches/feature%2Fnested", r.URL.EscapedPath())
		assert.Equal(t, "100", r.URL.Query().Get("per_page"))
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		header := make(http.Header)
		body := `[{"type":"future_rule","ruleset_id":11,"ruleset_source":"fixture-org/fixture-repo"}]`
		if page == "1" {
			header.Set("Link", `<https://api.example.test/repos/fixture-org/fixture-repo/rules/branches/feature%2Fnested?page=2>; rel="next"`)
		} else {
			body = `[{"type":"creation","ruleset_id":12,"ruleset_source":"fixture-org"}]`
		}
		return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	g := newTestClient(t, "https://api.example.test/", transport)
	rules, err := g.ListRepositoryBranchRules(t.Context(), "fixture-org", "fixture-repo", "feature/nested")
	require.NoError(t, err)
	require.Equal(t, []string{"1", "2"}, pages)
	require.Len(t, rules, 2)
	assert.JSONEq(t, `{"type":"future_rule","ruleset_id":11,"ruleset_source":"fixture-org/fixture-repo"}`, string(*rules[0]))
	assert.JSONEq(t, `{"type":"creation","ruleset_id":12,"ruleset_source":"fixture-org"}`, string(*rules[1]))
}

func TestListRepositoryBranchRulesErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		link   string
	}{
		{"API error", http.StatusForbidden, `{"message":"forbidden"}`, ""},
		{"null response", http.StatusOK, `null`, ""},
		{"repeated page", http.StatusOK, `[]`, `<https://api.example.test/repos/fixture-org/fixture-repo/rules/branches/main?page=1>; rel="next"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				header := make(http.Header)
				if tt.link != "" {
					header.Set("Link", tt.link)
				}
				return &http.Response{StatusCode: tt.status, Header: header, Body: io.NopCloser(strings.NewReader(tt.body)), Request: r}, nil
			})
			g := newTestClient(t, "https://api.example.test/", transport)
			rules, err := g.ListRepositoryBranchRules(t.Context(), "fixture-org", "fixture-repo", "main")
			require.Error(t, err)
			assert.Nil(t, rules)
			if tt.status == http.StatusForbidden {
				var responseErr *github.ErrorResponse
				assert.True(t, errors.As(err, &responseErr))
			}
		})
	}
}

func TestGetRepositoryRulesetRaw(t *testing.T) {
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		assert.Equal(t, "/repos/fixture-org/fixture-repo/rulesets/11", r.URL.Path)
		assert.Equal(t, "true", r.URL.Query().Get("includes_parents"))
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(`{"id":11,"rules":[{"type":"future_rule"}],"conditions":{"future_selector":{}}}`)),
			Request:    r,
		}, nil
	})
	g := newTestClient(t, "https://api.example.test/", transport)
	ruleset, err := g.GetRepositoryRulesetRaw(t.Context(), "fixture-org", "fixture-repo", 11, true)
	require.NoError(t, err)
	assert.JSONEq(t, `{"id":11,"rules":[{"type":"future_rule"}],"conditions":{"future_selector":{}}}`, string(ruleset))
}

func TestListRepositoryRulesetsInvalidPagination(t *testing.T) {
	tests := []struct {
		name string
		body string
		link string
	}{
		{"null response", `null`, ""},
		{"repeated first page", `[]`, `<https://api.example.test/repos/fixture-org/fixture-repo/rulesets?page=1>; rel="next"`},
		{"repeated later page", `[]`, `<https://api.example.test/repos/fixture-org/fixture-repo/rulesets?page=2>; rel="next"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
				header := make(http.Header)
				if tt.link != "" {
					header.Set("Link", tt.link)
				}
				return &http.Response{StatusCode: http.StatusOK, Header: header, Body: io.NopCloser(strings.NewReader(tt.body)), Request: r}, nil
			})
			g := newTestClient(t, "https://api.example.test/", transport)
			rulesets, err := g.ListRepositoryRulesets(t.Context(), "fixture-org", "fixture-repo", true)
			require.Error(t, err)
			assert.Nil(t, rulesets)
		})
	}
}
