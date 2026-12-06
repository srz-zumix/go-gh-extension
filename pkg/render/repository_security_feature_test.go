package render

import (
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
)

func TestRenderRepositorySecurityFeatureStatusTable(t *testing.T) {
	paused, unpaused := true, false
	for _, tt := range []struct {
		name   string
		status *gh.RepositorySecurityFeatureStatus
		want   [][]string
	}{
		{
			name:   "paused",
			status: &gh.RepositorySecurityFeatureStatus{Feature: "automated-security-fixes", Enabled: true, Paused: &paused},
			want:   [][]string{{"FIELD", "VALUE"}, {"Feature", "automated-security-fixes"}, {"Enabled", "YES"}, {"Paused", "YES"}},
		},
		{
			name:   "not paused",
			status: &gh.RepositorySecurityFeatureStatus{Feature: "automated-security-fixes", Enabled: true, Paused: &unpaused},
			want:   [][]string{{"FIELD", "VALUE"}, {"Feature", "automated-security-fixes"}, {"Enabled", "YES"}, {"Paused", "NO"}},
		},
		{
			name:   "without paused",
			status: &gh.RepositorySecurityFeatureStatus{Feature: "vulnerability-alerts"},
			want:   [][]string{{"FIELD", "VALUE"}, {"Feature", "vulnerability-alerts"}, {"Enabled", "NO"}},
		},
	} {
		for _, markdown := range []bool{false, true} {
			name := tt.name + "/" + map[bool]string{false: "text", true: "markdown"}[markdown]
			t.Run(name, func(t *testing.T) {
				r := NewStringRenderer(nil)
				r.Renderer.Markdown = markdown
				var err error
				logs := captureLogs(t, func() {
					err = r.Renderer.RenderRepositorySecurityFeatureStatus(tt.status)
				})
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(logs, "markdown output is not supported") {
					t.Fatalf("unexpected Markdown warning: %s", logs)
				}
				assertFieldValueTable(t, r.Stdout.String(), markdown, tt.want)
				if markdown {
					logs = captureLogs(t, func() {
						err = renderUnsupportedMarkdownExample(&r.Renderer)
					})
					if err != nil {
						t.Fatal(err)
					}
					if !strings.Contains(logs, "markdown output is not supported") || !strings.Contains(logs, "function=RenderDotGraphEdge") {
						t.Fatalf("subsequent unsupported renderer did not warn: %s", logs)
					}
				}
			})
		}
	}
}

func TestRenderRepositorySecurityFeatureStatusMarkdownEscaping(t *testing.T) {
	status := &gh.RepositorySecurityFeatureStatus{Feature: "sample|<group>\n`name`\\path"}
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderRepositorySecurityFeatureStatus(status); err != nil {
		t.Fatal(err)
	}
	assertFieldValueTable(t, r.Stdout.String(), true, [][]string{
		{"FIELD", "VALUE"},
		{"Feature", "sample\\|&lt;group&gt;<br>\\`name\\`\\\\path"},
		{"Enabled", "NO"},
	})
}

func TestRenderRepositorySecurityFeatureStatusNilAndExporter(t *testing.T) {
	for _, markdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "nil/text", true: "nil/markdown"}[markdown], func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = markdown
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderRepositorySecurityFeatureStatus(nil)
			})
			if err != nil || r.Stdout.Len() != 0 || strings.Contains(logs, "markdown output is not supported") {
				t.Errorf("nil status: error = %v, output = %q, logs = %q", err, r.Stdout.String(), logs)
			}
		})
	}
	unpaused := false
	for _, tt := range []struct {
		name   string
		status *gh.RepositorySecurityFeatureStatus
	}{
		{"status", &gh.RepositorySecurityFeatureStatus{Feature: "automated-security-fixes", Enabled: true, Paused: &unpaused}},
		{"nil", nil},
	} {
		t.Run("exporter/"+tt.name, func(t *testing.T) {
			r := NewStringRenderer(cmdutil.NewJSONExporter())
			r.Renderer.Markdown = true
			if err := r.Renderer.RenderRepositorySecurityFeatureStatus(tt.status); err != nil {
				t.Fatal(err)
			}
			var got *gh.RepositorySecurityFeatureStatus
			if err := json.Unmarshal(r.Stdout.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON output %q: %v", r.Stdout.String(), err)
			}
			if !reflect.DeepEqual(got, tt.status) {
				t.Errorf("exported status = %#v, want %#v", got, tt.status)
			}
		})
	}
	failure := errors.New("export failed")
	r := NewStringRenderer(failingDiffExporter{err: failure})
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderRepositorySecurityFeatureStatus(nil); !errors.Is(err, failure) {
		t.Errorf("export error = %v, want %v", err, failure)
	}
}

func TestRenderRepositorySecurityFeatureStatusOutputErrors(t *testing.T) {
	failure := errors.New("output failed")
	for _, markdown := range []bool{false, true} {
		for _, tt := range []struct {
			name     string
			writeErr error
			wantErr  error
		}{
			{"write error", failure, failure},
			{"short write", nil, io.ErrShortWrite},
		} {
			name := map[bool]string{false: "text", true: "markdown"}[markdown] + "/" + tt.name
			t.Run(name, func(t *testing.T) {
				r := NewStringRenderer(nil)
				r.Renderer.Markdown = markdown
				writer := &failingTableOutput{err: tt.writeErr}
				if markdown {
					writer.skipWrites = 1
				}
				r.Renderer.IO.Out = writer
				if err := r.Renderer.RenderRepositorySecurityFeatureStatus(&gh.RepositorySecurityFeatureStatus{}); !errors.Is(err, tt.wantErr) {
					t.Errorf("output error = %v, want %v", err, tt.wantErr)
				}
			})
		}
	}
}
