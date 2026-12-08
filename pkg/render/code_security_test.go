package render

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/google/go-github/v93/github"
)

func TestRenderCodeSecurityConfigurationTextAndMarkdown(t *testing.T) {
	timestamp := &github.Timestamp{Time: time.Date(2099, 1, 2, 3, 4, 5, 0, time.UTC)}
	description := strings.Repeat("long value ", 20) + "\n```\n| <tag> |\n``````\nlast  "
	config := &github.CodeSecurityConfiguration{
		ID:                                    github.Ptr(int64(7)),
		Name:                                  "sample configuration",
		Description:                           description,
		TargetType:                            github.Ptr("global"),
		Enforcement:                           github.Ptr("enforced"),
		AdvancedSecurity:                      github.Ptr("enabled"),
		CodeSecurity:                          github.Ptr("enabled"),
		SecretProtection:                      github.Ptr("disabled"),
		DependencyGraph:                       github.Ptr("enabled"),
		DependencyGraphAutosubmitAction:       github.Ptr("enabled"),
		DependabotAlerts:                      github.Ptr("enabled"),
		DependabotSecurityUpdates:             github.Ptr("disabled"),
		CodeScanningDefaultSetup:              github.Ptr("enabled"),
		CodeScanningDelegatedAlertDismissal:   github.Ptr("enabled"),
		SecretScanning:                        github.Ptr("enabled"),
		SecretScanningPushProtection:          github.Ptr("enabled"),
		SecretScanningDelegatedBypass:         github.Ptr("enabled"),
		SecretScanningValidityChecks:          github.Ptr("disabled"),
		SecretScanningNonProviderPatterns:     github.Ptr("enabled"),
		SecretScanningGenericSecrets:          github.Ptr("disabled"),
		SecretScanningDelegatedAlertDismissal: github.Ptr("enabled"),
		PrivateVulnerabilityReporting:         github.Ptr("enabled"),
		HTMLURL:                               github.Ptr("https://example.invalid/security/configurations/7"),
		CreatedAt:                             timestamp,
		UpdatedAt:                             timestamp,
	}
	fields := []struct {
		label string
		value string
	}{
		{"ID:", "7"},
		{"Name:", "sample configuration"},
		{"Description:", description},
		{"Target Type:", "global"},
		{"Enforcement:", "enforced"},
		{"Advanced Security:", "enabled"},
		{"Code Security:", "enabled"},
		{"Secret Protection:", "disabled"},
		{"Dependency Graph:", "enabled"},
		{"Dep. Graph Autosubmit:", "enabled"},
		{"Dependabot Alerts:", "enabled"},
		{"Dependabot Security Updates:", "disabled"},
		{"Code Scanning Default Setup:", "enabled"},
		{"Code Scanning Delegated Dismissal:", "enabled"},
		{"Secret Scanning:", "enabled"},
		{"Secret Scanning Push Protection:", "enabled"},
		{"Secret Scanning Delegated Bypass:", "enabled"},
		{"Secret Scanning Validity Checks:", "disabled"},
		{"Secret Scanning Non-Provider Patterns:", "enabled"},
		{"Secret Scanning Generic Secrets:", "disabled"},
		{"Secret Scanning Delegated Dismissal:", "enabled"},
		{"Private Vulnerability Reporting:", "enabled"},
		{"URL:", "https://example.invalid/security/configurations/7"},
		{"Created:", "2099-01-02 03:04:05"},
		{"Updated:", "2099-01-02 03:04:05"},
	}
	var wantText strings.Builder
	for _, field := range fields {
		if _, err := fmt.Fprintf(&wantText, "%-37s %s\n", field.label, field.value); err != nil {
			t.Fatal(err)
		}
	}
	text := NewStringRenderer(nil)
	if err := text.Renderer.RenderCodeSecurityConfiguration(config); err != nil {
		t.Fatal(err)
	}
	if got := text.Stdout.String(); got != wantText.String() {
		t.Fatalf("text output = %q, want %q", got, wantText.String())
	}

	markdown := NewStringRenderer(nil)
	markdown.Renderer.Markdown = true
	var err error
	logs := captureLogs(t, func() {
		err = markdown.Renderer.RenderCodeSecurityConfiguration(config)
	})
	if err != nil {
		t.Fatal(err)
	}
	fence := strings.Repeat("`", 7)
	wantMarkdown := "\n\n" + fence + "\n" + wantText.String() + fence + "\n\n"
	if got := markdown.Stdout.String(); got != wantMarkdown {
		t.Fatalf("Markdown output = %q, want %q", got, wantMarkdown)
	}
	if strings.Contains(logs, "markdown output is not supported") {
		t.Fatalf("unexpected Markdown warning: %s", logs)
	}
	logs = captureLogs(t, func() {
		err = renderUnsupportedMarkdownExample(&markdown.Renderer)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs, "markdown output is not supported") || !strings.Contains(logs, "function=RenderPermission") {
		t.Fatalf("subsequent unsupported renderer did not warn: %s", logs)
	}
}

func TestRenderCodeSecurityConfigurationMarkdownShortValues(t *testing.T) {
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderCodeSecurityConfiguration(&github.CodeSecurityConfiguration{
		Name: "sample", Description: "short",
	}); err != nil {
		t.Fatal(err)
	}
	output := r.Stdout.String()
	if !strings.HasPrefix(output, "\n\n```\n") || !strings.HasSuffix(output, "```\n\n") {
		t.Fatalf("short values were not rendered in a code block: %q", output)
	}
	for _, label := range []string{
		"Code Security:",
		"Secret Protection:",
		"Code Scanning Delegated Dismissal:",
		"Secret Scanning Delegated Bypass:",
		"Secret Scanning Validity Checks:",
		"Secret Scanning Non-Provider Patterns:",
		"Secret Scanning Generic Secrets:",
		"Secret Scanning Delegated Dismissal:",
	} {
		if strings.Contains(output, label) {
			t.Errorf("unexpected optional field %q in %q", label, output)
		}
	}
}

func TestRenderCodeSecurityConfigurationNilAndExporter(t *testing.T) {
	for _, markdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "markdown"}[markdown], func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = markdown
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderCodeSecurityConfiguration(nil)
			})
			if err != nil || r.Stdout.Len() != 0 || strings.Contains(logs, "markdown output is not supported") {
				t.Errorf("nil configuration: error = %v, output = %q, logs = %q", err, r.Stdout.String(), logs)
			}
		})
	}
	for _, tt := range []struct {
		name   string
		config *github.CodeSecurityConfiguration
	}{
		{"configuration", &github.CodeSecurityConfiguration{Name: "sample", Description: "short"}},
		{"nil", nil},
	} {
		t.Run("exporter/"+tt.name, func(t *testing.T) {
			r := NewStringRenderer(cmdutil.NewJSONExporter())
			r.Renderer.Markdown = true
			if err := r.Renderer.RenderCodeSecurityConfiguration(tt.config); err != nil {
				t.Fatal(err)
			}
			var got *github.CodeSecurityConfiguration
			if err := json.Unmarshal(r.Stdout.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON output %q: %v", r.Stdout.String(), err)
			}
			if !reflect.DeepEqual(got, tt.config) {
				t.Errorf("exported configuration = %#v, want %#v", got, tt.config)
			}
		})
	}
	failure := errors.New("export failed")
	r := NewStringRenderer(failingDiffExporter{err: failure})
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderCodeSecurityConfiguration(nil); !errors.Is(err, failure) {
		t.Errorf("export error = %v, want %v", err, failure)
	}
}

func TestRenderCodeSecurityConfigurationOutputErrors(t *testing.T) {
	failure := errors.New("output failed")
	for _, tt := range []struct {
		name     string
		markdown bool
		writeErr error
		wantErr  error
	}{
		{"text write error", false, failure, nil},
		{"Markdown write error", true, failure, failure},
		{"Markdown short write", true, nil, io.ErrShortWrite},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = tt.markdown
			r.Renderer.IO.Out = &failingTableOutput{err: tt.writeErr}
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderCodeSecurityConfiguration(&github.CodeSecurityConfiguration{})
			})
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("output error = %v, want %v", err, tt.wantErr)
			}
			if !tt.markdown && !strings.Contains(logs, "rendering error") {
				t.Errorf("missing text output error log: %q", logs)
			}
		})
	}
}

func TestRenderCodeSecurityConfigurationNestedMarkdown(t *testing.T) {
	config := &github.CodeSecurityConfiguration{
		Name:         "sample",
		Description:  strings.Repeat("long value ", 20) + "\n```\n# literal heading\n``````\nlast  ",
		CodeSecurity: github.Ptr("enabled"),
	}
	body := NewStringRenderer(nil)
	if err := body.Renderer.RenderCodeSecurityConfiguration(config); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name   string
		prefix string
		render func(*Renderer, *github.CodeSecurityConfiguration) error
	}{
		{
			"default",
			"Default For:    all\n",
			func(r *Renderer, config *github.CodeSecurityConfiguration) error {
				return r.RenderDefaultCodeSecurityConfiguration(&github.CodeSecurityConfigurationWithDefaultForNewRepos{
					DefaultForNewRepos: github.Ptr("all"), Configuration: config,
				})
			},
		},
		{
			"repository",
			"State:     attached\n",
			func(r *Renderer, config *github.CodeSecurityConfiguration) error {
				return r.RenderRepositoryCodeSecurityConfiguration(&github.RepositoryCodeSecurityConfiguration{
					State: github.Ptr("attached"), Configuration: config,
				})
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, input := range []struct {
				name   string
				config *github.CodeSecurityConfiguration
				body   string
				fence  string
			}{
				{"with configuration", config, "\n" + body.Stdout.String(), "```````"},
				{"without configuration", nil, "", "```"},
			} {
				for _, markdown := range []bool{false, true} {
					name := input.name + "/" + map[bool]string{false: "text", true: "markdown"}[markdown]
					t.Run(name, func(t *testing.T) {
						r := NewStringRenderer(nil)
						r.Renderer.Markdown = markdown
						var err error
						logs := captureLogs(t, func() {
							err = tt.render(&r.Renderer, input.config)
						})
						if err != nil {
							t.Fatal(err)
						}
						want := tt.prefix + input.body
						if markdown {
							want = "\n\n" + input.fence + "\n" + want + input.fence + "\n\n"
						}
						if got := r.Stdout.String(); got != want {
							t.Errorf("nested output = %q, want %q", got, want)
						}
						if strings.Contains(logs, "markdown output is not supported") {
							t.Fatalf("unexpected Markdown warning: %s", logs)
						}
						if markdown {
							assertUnsupportedRendererStillWarns(t, &r.Renderer)
						}
					})
				}
			}
		})
	}
}

func TestRenderNestedCodeSecurityConfigurationNilAndExporter(t *testing.T) {
	config := &github.CodeSecurityConfiguration{Name: "sample", Description: "example detail"}
	defaultConfig := &github.CodeSecurityConfigurationWithDefaultForNewRepos{
		DefaultForNewRepos: github.Ptr("all"), Configuration: config,
	}
	repositoryConfig := &github.RepositoryCodeSecurityConfiguration{
		State: github.Ptr("attached"), Configuration: config,
	}
	for _, tt := range []struct {
		name      string
		value     any
		render    func(*Renderer) error
		renderNil func(*Renderer) error
	}{
		{
			"default", defaultConfig,
			func(r *Renderer) error { return r.RenderDefaultCodeSecurityConfiguration(defaultConfig) },
			func(r *Renderer) error { return r.RenderDefaultCodeSecurityConfiguration(nil) },
		},
		{
			"repository", repositoryConfig,
			func(r *Renderer) error { return r.RenderRepositoryCodeSecurityConfiguration(repositoryConfig) },
			func(r *Renderer) error { return r.RenderRepositoryCodeSecurityConfiguration(nil) },
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, markdown := range []bool{false, true} {
				t.Run(map[bool]string{false: "nil/text", true: "nil/markdown"}[markdown], func(t *testing.T) {
					r := NewStringRenderer(nil)
					r.Renderer.Markdown = markdown
					var err error
					logs := captureLogs(t, func() { err = tt.renderNil(&r.Renderer) })
					if err != nil || r.Stdout.Len() != 0 || strings.Contains(logs, "markdown output is not supported") {
						t.Errorf("nil input: error = %v, output = %q, logs = %q", err, r.Stdout.String(), logs)
					}
				})
			}

			for _, input := range []struct {
				name   string
				value  any
				render func(*Renderer) error
			}{
				{"value", tt.value, tt.render},
				{"nil", nil, tt.renderNil},
			} {
				t.Run("exporter/"+input.name, func(t *testing.T) {
					r := NewStringRenderer(cmdutil.NewJSONExporter())
					r.Renderer.Markdown = true
					if err := input.render(&r.Renderer); err != nil {
						t.Fatal(err)
					}
					expected, err := json.Marshal(input.value)
					if err != nil {
						t.Fatal(err)
					}
					var got, want any
					if err := json.Unmarshal(r.Stdout.Bytes(), &got); err != nil {
						t.Fatalf("invalid exported JSON %q: %v", r.Stdout.String(), err)
					}
					if err := json.Unmarshal(expected, &want); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Errorf("exported JSON = %#v, want %#v", got, want)
					}
				})
			}
			t.Run("exporter/error", func(t *testing.T) {
				failure := errors.New("export failed")
				r := NewStringRenderer(failingDiffExporter{err: failure})
				r.Renderer.Markdown = true
				if err := tt.renderNil(&r.Renderer); !errors.Is(err, failure) {
					t.Errorf("export error = %v, want %v", err, failure)
				}
			})
		})
	}
}

func TestRenderNestedCodeSecurityConfigurationOutputErrors(t *testing.T) {
	for _, tt := range []struct {
		name   string
		render func(*Renderer, *github.CodeSecurityConfiguration) error
	}{
		{
			"default",
			func(r *Renderer, config *github.CodeSecurityConfiguration) error {
				return r.RenderDefaultCodeSecurityConfiguration(&github.CodeSecurityConfigurationWithDefaultForNewRepos{Configuration: config})
			},
		},
		{
			"repository",
			func(r *Renderer, config *github.CodeSecurityConfiguration) error {
				return r.RenderRepositoryCodeSecurityConfiguration(&github.RepositoryCodeSecurityConfiguration{Configuration: config})
			},
		},
	} {
		failure := errors.New("output failed")
		for _, output := range []struct {
			name string
			err  error
			want error
		}{
			{"write error", failure, failure},
			{"short write", nil, io.ErrShortWrite},
		} {
			for _, config := range []*github.CodeSecurityConfiguration{nil, {Name: "sample"}} {
				name := tt.name + "/" + output.name
				if config == nil {
					name += "/without configuration"
				} else {
					name += "/with configuration"
				}
				t.Run(name, func(t *testing.T) {
					r := NewStringRenderer(nil)
					r.Renderer.Markdown = true
					r.Renderer.IO.Out = &failingTableOutput{err: output.err}
					if err := tt.render(&r.Renderer, config); !errors.Is(err, output.want) {
						t.Errorf("output error = %v, want %v", err, output.want)
					}
				})
			}
		}
	}
}
