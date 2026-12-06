package render

import (
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
)

func TestRenderWorkflowDependenciesMarkdown(t *testing.T) {
	deps := []parser.WorkflowDependency{{
		Source:     ".github/workflows/sample````.yml",
		Repository: repository.Repository{Host: "example.invalid", Owner: "sample-owner", Name: "sample-repo"},
		Actions: []parser.ActionReference{
			{Owner: "sample-owner", Repo: "sample-action", Ref: "v1", Using: "node20"},
		},
	}}
	for _, tt := range []struct {
		name   string
		info   string
		render func(*Renderer, []parser.WorkflowDependency) error
	}{
		{"tree", "", (*Renderer).RenderTreeWorkflowDependencies},
		{"dot", "", (*Renderer).RenderDotWorkflowDependencies},
		{"drawio", "", (*Renderer).RenderDrawioWorkflowDependencies},
		{"mermaid", "mermaid", (*Renderer).RenderMermaidWorkflowDependencies},
	} {
		t.Run(tt.name, func(t *testing.T) {
			raw := NewStringRenderer(nil)
			if err := tt.render(&raw.Renderer, deps); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(raw.Stdout.String(), "````") {
				t.Fatalf("raw output does not exercise a fence collision: %q", raw.Stdout.String())
			}
			for _, useDispatcher := range []bool{false, true} {
				name := map[bool]string{false: "direct", true: "dispatcher"}[useDispatcher]
				t.Run(name, func(t *testing.T) {
					r := NewStringRenderer(nil)
					r.Renderer.Markdown = true
					if _, err := r.Stdout.WriteString("before"); err != nil {
						t.Fatal(err)
					}
					var err error
					logs := captureLogs(t, func() {
						if useDispatcher {
							err = r.Renderer.RenderWorkflowDependenciesWithFormat(tt.name, deps, nil)
						} else {
							err = tt.render(&r.Renderer, deps)
						}
					})
					if err != nil {
						t.Fatal(err)
					}
					r.Renderer.writeLine("after")
					want := "before\n\n`````" + tt.info + "\n" + raw.Stdout.String() + "`````\n\nafter\n"
					if got := r.Stdout.String(); got != want {
						t.Fatalf("Markdown output = %q, want %q", got, want)
					}
					if strings.Contains(logs, "markdown output is not supported") {
						t.Fatalf("unexpected Markdown warning: %s", logs)
					}
					logs = captureLogs(t, func() {
						err = r.Renderer.RenderDotGraphEdge([]gh.GraphEdge{{From: "sample-from", To: "sample-to"}})
					})
					if err != nil {
						t.Fatal(err)
					}
					if !strings.Contains(logs, "function=RenderDotGraphEdge") {
						t.Fatalf("subsequent unsupported renderer did not warn: %s", logs)
					}
				})
			}
			t.Run("empty input", func(t *testing.T) {
				raw := NewStringRenderer(nil)
				if err := tt.render(&raw.Renderer, nil); err != nil {
					t.Fatal(err)
				}
				r := NewStringRenderer(nil)
				r.Renderer.Markdown = true
				if err := tt.render(&r.Renderer, nil); err != nil {
					t.Fatal(err)
				}
				want := "\n\n```" + tt.info + "\n" + raw.Stdout.String() + "```\n\n"
				if got := r.Stdout.String(); got != want {
					t.Errorf("empty output = %q, want %q", got, want)
				}
			})
			t.Run("exporter", func(t *testing.T) {
				r := NewStringRenderer(cmdutil.NewJSONExporter())
				r.Renderer.Markdown = true
				if err := tt.render(&r.Renderer, deps); err != nil {
					t.Fatal(err)
				}
				expectedJSON, err := json.Marshal(deps)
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
			t.Run("exporter error", func(t *testing.T) {
				failure := errors.New("export failed")
				r := NewStringRenderer(failingDiffExporter{err: failure})
				r.Renderer.Markdown = true
				if err := tt.render(&r.Renderer, nil); !errors.Is(err, failure) {
					t.Errorf("export error = %v, want %v", err, failure)
				}
			})
			failure := errors.New("output failed")
			for _, output := range []struct {
				name string
				err  error
				want error
			}{
				{"write error", failure, failure},
				{"short write", nil, io.ErrShortWrite},
			} {
				t.Run(output.name, func(t *testing.T) {
					r := NewStringRenderer(nil)
					r.Renderer.Markdown = true
					r.Renderer.IO.Out = &failingTableOutput{err: output.err}
					if err := tt.render(&r.Renderer, deps); !errors.Is(err, output.want) {
						t.Errorf("output error = %v, want %v", err, output.want)
					}
				})
			}
		})
	}
}

func TestRenderTreeWorkflowDependenciesMarkdownNoRoots(t *testing.T) {
	deps := []parser.WorkflowDependency{{
		Source:  "sample/action.yml",
		Actions: []parser.ActionReference{{Raw: "./sample", IsLocal: true}},
	}}
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderTreeWorkflowDependencies(deps); err != nil {
		t.Fatal(err)
	}
	if r.Stdout.Len() != 0 {
		t.Errorf("tree without roots produced output: %q", r.Stdout.String())
	}
}

func TestRenderMarkdownWorkflowDependenciesUnchanged(t *testing.T) {
	deps := []parser.WorkflowDependency{{
		Source:  "sample.yml",
		Actions: []parser.ActionReference{{Owner: "sample-owner", Repo: "sample-action"}},
	}}
	raw := NewStringRenderer(nil)
	if err := raw.Renderer.RenderMermaidWorkflowDependencies(deps); err != nil {
		t.Fatal(err)
	}
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderMarkdownWorkflowDependencies(deps); err != nil {
		t.Fatal(err)
	}
	want := "```mermaid\n" + raw.Stdout.String() + "```\n"
	if got := r.Stdout.String(); got != want {
		t.Errorf("explicit Markdown output = %q, want %q", got, want)
	}
}
