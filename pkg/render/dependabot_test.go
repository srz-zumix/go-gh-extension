package render

import (
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/google/go-github/v93/github"
)

func TestRenderDependabotAlertTextAndMarkdown(t *testing.T) {
	timestamp := &github.Timestamp{Time: time.Date(2099, 1, 2, 3, 4, 5, 0, time.UTC)}
	alert := &github.DependabotAlert{
		Number: github.Ptr(7),
		State:  github.Ptr("dismissed"),
		Dependency: &github.Dependency{
			Package:      &github.VulnerabilityPackage{Name: github.Ptr("sample-library"), Ecosystem: github.Ptr("npm")},
			ManifestPath: github.Ptr("package-lock.json"),
			Scope:        github.Ptr("runtime"),
		},
		SecurityAdvisory: &github.DependabotSecurityAdvisory{
			Severity: github.Ptr("high"),
			GHSAID:   github.Ptr("GHSA-2xxx-2xxx-2xxx"),
			CVEID:    github.Ptr("CVE-2099-0001"),
			Summary:  github.Ptr("Example advisory"),
			CVSS: &github.AdvisoryCVSS{
				Score:        github.Ptr(7.5),
				VectorString: github.Ptr("CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:N/A:H"),
			},
		},
		SecurityVulnerability: &github.AdvisoryVulnerability{
			VulnerableVersionRange: github.Ptr("< 2.0.0"),
			FirstPatchedVersion:    &github.FirstPatchedVersion{Identifier: github.Ptr("2.0.0")},
		},
		HTMLURL:          github.Ptr("https://example.invalid/advisories/7"),
		CreatedAt:        timestamp,
		UpdatedAt:        timestamp,
		DismissedAt:      timestamp,
		DismissedReason:  github.Ptr("not_used"),
		DismissedComment: github.Ptr("example comment"),
	}
	wantText := "Number:      7\n" +
		"State:       dismissed\n" +
		"Package:     sample-library (npm)\n" +
		"Manifest:    package-lock.json\n" +
		"Scope:       runtime\n" +
		"Severity:    high\n" +
		"GHSA ID:     GHSA-2xxx-2xxx-2xxx\n" +
		"CVE ID:      CVE-2099-0001\n" +
		"Summary:     Example advisory\n" +
		"CVSS:        7.5 (CVSS:3.1/AV:N/AC:L/PR:N/UI:N/S:U/C:N/I:N/A:H)\n" +
		"Vulnerable:  < 2.0.0\n" +
		"Patched:     2.0.0\n" +
		"URL:         https://example.invalid/advisories/7\n" +
		"Created:     2099-01-02 03:04:05\n" +
		"Updated:     2099-01-02 03:04:05\n" +
		"Dismissed:   2099-01-02 03:04:05\n" +
		"Reason:      not_used\n" +
		"Comment:     example comment\n"

	text := NewStringRenderer(nil)
	if err := text.Renderer.RenderDependabotAlert(alert); err != nil {
		t.Fatal(err)
	}
	if got := text.Stdout.String(); got != wantText {
		t.Fatalf("text output = %q, want %q", got, wantText)
	}

	markdown := NewStringRenderer(nil)
	markdown.Renderer.Markdown = true
	if _, err := markdown.Stdout.WriteString("before"); err != nil {
		t.Fatal(err)
	}
	var err error
	logs := captureLogs(t, func() {
		err = markdown.Renderer.RenderDependabotAlert(alert)
	})
	if err != nil {
		t.Fatal(err)
	}
	markdown.Renderer.writeLine("after")
	wantMarkdown := "before\n\n```\n" + wantText + "```\n\nafter\n"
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
	if !strings.Contains(logs, "markdown output is not supported") || !strings.Contains(logs, "function=RenderDotGraphEdge") {
		t.Fatalf("subsequent unsupported renderer did not warn: %s", logs)
	}
}

func TestRenderDependabotAlertMarkdownFence(t *testing.T) {
	alert := &github.DependabotAlert{
		SecurityAdvisory: &github.DependabotSecurityAdvisory{
			Summary: github.Ptr("first\n```\n# not a heading\n``````\nlast  "),
		},
		FixedAt: &github.Timestamp{Time: time.Date(2099, 1, 2, 3, 4, 5, 0, time.UTC)},
	}
	text := NewStringRenderer(nil)
	if err := text.Renderer.RenderDependabotAlert(alert); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text.Stdout.String(), "last  \n") || !strings.Contains(text.Stdout.String(), "Fixed:       2099-01-02 03:04:05\n") {
		t.Fatalf("text output lost the summary whitespace or fixed time: %q", text.Stdout.String())
	}

	markdown := NewStringRenderer(nil)
	markdown.Renderer.Markdown = true
	if err := markdown.Renderer.RenderDependabotAlert(alert); err != nil {
		t.Fatal(err)
	}
	fence := strings.Repeat("`", 7)
	want := "\n\n" + fence + "\n" + text.Stdout.String() + fence + "\n\n"
	if got := markdown.Stdout.String(); got != want {
		t.Fatalf("Markdown fence or content = %q, want %q", got, want)
	}
}

func TestWriteMarkdownCodeBlock(t *testing.T) {
	for _, tt := range []struct {
		name    string
		content string
		want    string
	}{
		{"empty", "", "\n\n```\n```\n\n"},
		{"without final newline", "example", "\n\n```\nexample\n```\n\n"},
		{"with final newline", "example\n", "\n\n```\nexample\n```\n\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(nil)
			if err := r.Renderer.writeMarkdownCodeBlock(tt.content); err != nil {
				t.Fatal(err)
			}
			if got := r.Stdout.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRenderDependabotAlertNil(t *testing.T) {
	for _, markdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "markdown"}[markdown], func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = markdown
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderDependabotAlert(nil)
			})
			if err != nil || r.Stdout.Len() != 0 || strings.Contains(logs, "markdown output is not supported") {
				t.Errorf("nil alert: error = %v, output = %q, logs = %q", err, r.Stdout.String(), logs)
			}
		})
	}
}

func TestRenderDependabotAlertExporter(t *testing.T) {
	for _, tt := range []struct {
		name  string
		alert *github.DependabotAlert
	}{
		{"alert", &github.DependabotAlert{Number: github.Ptr(7), State: github.Ptr("open")}},
		{"nil", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(cmdutil.NewJSONExporter())
			r.Renderer.Markdown = true
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderDependabotAlert(tt.alert)
			})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(logs, "markdown output is not supported") {
				t.Fatalf("unexpected Markdown warning: %s", logs)
			}
			var got *github.DependabotAlert
			if err := json.Unmarshal(r.Stdout.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON output %q: %v", r.Stdout.String(), err)
			}
			if !reflect.DeepEqual(got, tt.alert) {
				t.Errorf("exported alert = %#v, want %#v", got, tt.alert)
			}
		})
	}

	failure := errors.New("export failed")
	r := NewStringRenderer(failingDiffExporter{err: failure})
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderDependabotAlert(nil); !errors.Is(err, failure) {
		t.Errorf("export error = %v, want %v", err, failure)
	}
}

func TestRenderDependabotAlertOutputErrors(t *testing.T) {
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
				err = r.Renderer.RenderDependabotAlert(&github.DependabotAlert{})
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
