package render

import (
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/google/go-github/v93/github"
	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

func TestRenderSBOMMarkdown(t *testing.T) {
	longName := strings.Repeat("long", 30)
	sbom := &github.SBOM{SBOM: &github.SBOMInfo{
		Name:        github.Ptr("sample-sbom"),
		SPDXID:      github.Ptr("SPDXRef-DOCUMENT"),
		SPDXVersion: github.Ptr("SPDX-2.3"),
		Packages: []*github.RepoDependencies{
			{Name: github.Ptr("npm:sample-package"), VersionInfo: github.Ptr("1.2.3")},
			{Name: github.Ptr("plain-package"), VersionInfo: github.Ptr("4.5.6")},
			{Name: github.Ptr("maven:sample.group:sample-artifact"), VersionInfo: github.Ptr("2.0.0")},
			{Name: github.Ptr("generic:" + longName), VersionInfo: github.Ptr("1.0.0")},
			{Name: github.Ptr("generic:example````package"), VersionInfo: github.Ptr("1.0.0")},
			{VersionInfo: github.Ptr("1.0.0")},
			{Name: github.Ptr("missing-version")},
			{Name: github.Ptr(""), VersionInfo: github.Ptr("1.0.0")},
			{Name: github.Ptr("empty-version"), VersionInfo: github.Ptr("")},
		},
	}}
	url := "https://example.invalid/sbom/" + strings.Repeat("example-", 16) + "result"
	generation := &client.SBOMReportGeneration{SBOMURL: url}

	for _, tt := range []struct {
		name      string
		value     any
		render    func(*Renderer) error
		renderNil func(*Renderer) error
		wantText  string
		fence     string
	}{
		{
			name:      "package versions",
			value:     sbom,
			render:    func(r *Renderer) error { return r.RenderSBOMPackagesVersionList(sbom) },
			renderNil: func(r *Renderer) error { return r.RenderSBOMPackagesVersionList(nil) },
			wantText: "sample-package@1.2.3\n" +
				"plain-package@4.5.6\n" +
				"sample.group:sample-artifact@2.0.0\n" +
				longName + "@1.0.0\n" +
				"example````package@1.0.0\n",
			fence: "`````",
		},
		{
			name:      "report generation",
			value:     generation,
			render:    func(r *Renderer) error { return r.RenderSBOMReportGeneration(generation) },
			renderNil: func(r *Renderer) error { return r.RenderSBOMReportGeneration(nil) },
			wantText:  "SBOMURL: " + url + "\n",
			fence:     "```",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Run("text", func(t *testing.T) {
				r := NewStringRenderer(nil)
				if err := tt.render(&r.Renderer); err != nil {
					t.Fatal(err)
				}
				if got := r.Stdout.String(); got != tt.wantText {
					t.Fatalf("text output = %q, want %q", got, tt.wantText)
				}
			})
			t.Run("markdown", func(t *testing.T) {
				r := NewStringRenderer(nil)
				r.Renderer.Markdown = true
				if _, err := r.Stdout.WriteString("before"); err != nil {
					t.Fatal(err)
				}
				var err error
				logs := captureLogs(t, func() {
					err = tt.render(&r.Renderer)
				})
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(logs, "markdown output is not supported") {
					t.Fatalf("unexpected Markdown warning: %s", logs)
				}
				r.Renderer.writeLine("after")
				want := "before\n\n" + tt.fence + "\n" + tt.wantText + tt.fence + "\n\nafter\n"
				if got := r.Stdout.String(); got != want {
					t.Fatalf("Markdown output = %q, want %q", got, want)
				}
				logs = captureLogs(t, func() {
					err = renderUnsupportedMarkdownExample(&r.Renderer)
				})
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(logs, "markdown output is not supported") || !strings.Contains(logs, "function=RenderDotGraphEdge") {
					t.Fatalf("subsequent unsupported renderer did not warn: %s", logs)
				}
			})
			for _, markdown := range []bool{false, true} {
				t.Run(map[bool]string{false: "nil/text", true: "nil/markdown"}[markdown], func(t *testing.T) {
					r := NewStringRenderer(nil)
					r.Renderer.Markdown = markdown
					var err error
					logs := captureLogs(t, func() {
						err = tt.renderNil(&r.Renderer)
					})
					if err != nil || r.Stdout.Len() != 0 || strings.Contains(logs, "markdown output is not supported") {
						t.Errorf("nil input: error = %v, output = %q, logs = %q", err, r.Stdout.String(), logs)
					}
				})
			}
			for _, export := range []struct {
				name   string
				value  any
				render func(*Renderer) error
			}{
				{"value", tt.value, tt.render},
				{"nil", nil, tt.renderNil},
			} {
				t.Run("exporter/"+export.name, func(t *testing.T) {
					r := NewStringRenderer(cmdutil.NewJSONExporter())
					r.Renderer.Markdown = true
					var err error
					logs := captureLogs(t, func() {
						err = export.render(&r.Renderer)
					})
					if err != nil {
						t.Fatal(err)
					}
					if strings.Contains(logs, "markdown output is not supported") {
						t.Fatalf("unexpected Markdown warning: %s", logs)
					}
					expectedJSON, err := json.Marshal(export.value)
					if err != nil {
						t.Fatal(err)
					}
					var got, want any
					if err := json.Unmarshal(r.Stdout.Bytes(), &got); err != nil {
						t.Fatalf("invalid exported JSON %q: %v", r.Stdout.String(), err)
					}
					if err := json.Unmarshal(expectedJSON, &want); err != nil {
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
			failure := errors.New("output failed")
			for _, output := range []struct {
				name     string
				markdown bool
				writeErr error
				wantErr  error
			}{
				{"text write error", false, failure, nil},
				{"markdown write error", true, failure, failure},
				{"markdown short write", true, nil, io.ErrShortWrite},
			} {
				t.Run(output.name, func(t *testing.T) {
					r := NewStringRenderer(nil)
					r.Renderer.Markdown = output.markdown
					r.Renderer.IO.Out = &failingTableOutput{err: output.writeErr}
					var err error
					logs := captureLogs(t, func() {
						err = tt.render(&r.Renderer)
					})
					if !errors.Is(err, output.wantErr) {
						t.Errorf("output error = %v, want %v", err, output.wantErr)
					}
					if !output.markdown && !strings.Contains(logs, "rendering error") {
						t.Errorf("missing text output error log: %q", logs)
					}
				})
			}
		})
	}
}

func TestRenderSBOMPackagesVersionListEmpty(t *testing.T) {
	for _, tt := range []struct {
		name     string
		packages []*github.RepoDependencies
	}{
		{"empty", nil},
		{"all skipped", []*github.RepoDependencies{{Name: github.Ptr("missing-version")}}},
	} {
		for _, markdown := range []bool{false, true} {
			name := tt.name + "/" + map[bool]string{false: "text", true: "markdown"}[markdown]
			t.Run(name, func(t *testing.T) {
				r := NewStringRenderer(nil)
				r.Renderer.Markdown = markdown
				sbom := &github.SBOM{SBOM: &github.SBOMInfo{Packages: tt.packages}}
				if err := r.Renderer.RenderSBOMPackagesVersionList(sbom); err != nil {
					t.Fatal(err)
				}
				want := "\n"
				if markdown {
					want = "\n\n```\n\n```\n\n"
				}
				if got := r.Stdout.String(); got != want {
					t.Errorf("output = %q, want %q", got, want)
				}
			})
		}
	}
}

func TestRenderSBOMReportGenerationEmptyURL(t *testing.T) {
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderSBOMReportGeneration(&client.SBOMReportGeneration{}); err != nil {
		t.Fatal(err)
	}
	want := "\n\n```\nSBOMURL: \n```\n\n"
	if got := r.Stdout.String(); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}
