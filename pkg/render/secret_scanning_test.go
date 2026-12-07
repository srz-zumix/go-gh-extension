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

func TestRenderSecretScanningAlertTextAndMarkdown(t *testing.T) {
	timestamp := &github.Timestamp{Time: time.Date(2099, 1, 2, 3, 4, 5, 0, time.UTC)}
	url := "https://example.invalid/alerts/" + strings.Repeat("sample-", 15) + "7"
	alert := &github.SecretScanningAlert{
		Number:     github.Ptr(7),
		State:      github.Ptr("resolved"),
		SecretType: github.Ptr("sample_token"),
		Secret:     github.Ptr("test-placeholder-not-a-credential"),
		Validity:   github.Ptr("inactive"),
		Resolution: github.Ptr("revoked"),
		CreatedAt:  timestamp,
		UpdatedAt:  timestamp,
		HTMLURL:    github.Ptr(url),
	}
	wantText := "Number:      7\n" +
		"State:       resolved\n" +
		"Secret Type: sample_token\n" +
		"Validity:    inactive\n" +
		"Resolution:  revoked\n" +
		"Created At:  2099-01-02 03:04:05\n" +
		"Updated At:  2099-01-02 03:04:05\n" +
		"URL:         " + url + "\n"

	text := NewStringRenderer(nil)
	if err := text.Renderer.RenderSecretScanningAlert(alert); err != nil {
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
		err = markdown.Renderer.RenderSecretScanningAlert(alert)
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

func TestRenderSecretScanningAlertMarkdownFence(t *testing.T) {
	alert := &github.SecretScanningAlert{SecretType: github.Ptr("sample````pattern")}
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderSecretScanningAlert(alert); err != nil {
		t.Fatal(err)
	}
	want := "\n\n`````\n" +
		"Number:      \n" +
		"State:       \n" +
		"Secret Type: sample````pattern\n" +
		"Validity:    \n" +
		"Resolution:  \n" +
		"Created At:  \n" +
		"Updated At:  \n" +
		"URL:         \n" +
		"`````\n\n"
	if got := r.Stdout.String(); got != want {
		t.Errorf("Markdown output = %q, want %q", got, want)
	}
}

func TestRenderSecretScanningAlertNilAndExporter(t *testing.T) {
	for _, markdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "markdown"}[markdown], func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = markdown
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderSecretScanningAlert(nil)
			})
			if err != nil || r.Stdout.Len() != 0 || strings.Contains(logs, "markdown output is not supported") {
				t.Errorf("nil alert: error = %v, output = %q, logs = %q", err, r.Stdout.String(), logs)
			}
		})
	}
	for _, tt := range []struct {
		name  string
		alert *github.SecretScanningAlert
	}{
		{"alert", &github.SecretScanningAlert{Number: github.Ptr(7), State: github.Ptr("open")}},
		{"nil", nil},
	} {
		t.Run("exporter/"+tt.name, func(t *testing.T) {
			r := NewStringRenderer(cmdutil.NewJSONExporter())
			r.Renderer.Markdown = true
			if err := r.Renderer.RenderSecretScanningAlert(tt.alert); err != nil {
				t.Fatal(err)
			}
			var got *github.SecretScanningAlert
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
	if err := r.Renderer.RenderSecretScanningAlert(nil); !errors.Is(err, failure) {
		t.Errorf("export error = %v, want %v", err, failure)
	}
}

func TestRenderSecretScanningAlertOutputErrors(t *testing.T) {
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
				err = r.Renderer.RenderSecretScanningAlert(&github.SecretScanningAlert{})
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
