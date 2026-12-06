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
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
)

func TestRenderNamesMarkdownList(t *testing.T) {
	names := []*github.Label{
		{Name: "actions/checkout@v4"},
		{Name: "a*b"},
		{Name: "under_score"},
		{Name: "[link](example)"},
		{Name: "`code`"},
		{Name: "left|right"},
		{Name: "<tag>"},
		{Name: "line\nbreak"},
		{Name: "# urgent"},
		{Name: "- urgent"},
		{Name: "+ urgent"},
		{Name: "> urgent"},
		{Name: "1. urgent"},
		{Name: "2) urgent"},
		{Name: "==="},
		{Name: "    indented"},
	}
	want := "\n" +
		"- actions/checkout@v4\n" +
		"- a\\*b\n" +
		"- under\\_score\n" +
		"- \\[link\\](example)\n" +
		"- \\`code\\`\n" +
		"- left\\|right\n" +
		"- &lt;tag&gt;\n" +
		"- line<br>break\n" +
		"- \\# urgent\n" +
		"- \\- urgent\n" +
		"- \\+ urgent\n" +
		"- &gt; urgent\n" +
		"- 1\\. urgent\n" +
		"- 2\\) urgent\n" +
		"- \\===\n" +
		"- &#32;&#32;&#32;&#32;indented\n\n"
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	var err error
	logs := captureLogs(t, func() {
		err = r.Renderer.RenderNames(names)
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Stdout.String(); got != want {
		t.Fatalf("Markdown list = %q, want %q", got, want)
	}
	if strings.Contains(logs, "markdown output is not supported") {
		t.Fatalf("unexpected Markdown warning: %s", logs)
	}
	logs = captureLogs(t, func() {
		err = renderUnsupportedMarkdownExample(&r.Renderer)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs, "markdown output is not supported") || !strings.Contains(logs, "function=RenderDotGraphEdge") {
		t.Fatalf("supported name list consumed or suppressed the unsupported warning: %s", logs)
	}
}

func TestRenderNamesFormats(t *testing.T) {
	t.Run("text", func(t *testing.T) {
		r := NewStringRenderer(nil)
		if err := r.Renderer.RenderNames([]*github.Label{{Name: "first"}, {Name: "second"}}); err != nil {
			t.Fatal(err)
		}
		if got, want := r.Stdout.String(), "first\nsecond\n"; got != want {
			t.Errorf("text output = %q, want %q", got, want)
		}
	})
	t.Run("text separator", func(t *testing.T) {
		r := NewStringRenderer(nil)
		if err := r.Renderer.RenderNamesWithSeparator([]*github.Label{{Name: "first"}, {Name: "second"}}, ", "); err != nil {
			t.Fatal(err)
		}
		if got, want := r.Stdout.String(), "first, second\n"; got != want {
			t.Errorf("text output = %q, want %q", got, want)
		}
	})
	t.Run("Markdown separator becomes list", func(t *testing.T) {
		r := NewStringRenderer(nil)
		r.Renderer.Markdown = true
		if err := r.Renderer.RenderNamesWithSeparator([]*github.Label{{Name: "first"}, {Name: "second"}}, ", "); err != nil {
			t.Fatal(err)
		}
		if got, want := r.Stdout.String(), "\n- first\n- second\n\n"; got != want {
			t.Errorf("Markdown output = %q, want %q", got, want)
		}
	})
	t.Run("empty", func(t *testing.T) {
		r := NewStringRenderer(nil)
		r.Renderer.Markdown = true
		if err := r.Renderer.RenderNames([]*github.Label{}); err != nil {
			t.Fatal(err)
		}
		if r.Stdout.Len() != 0 {
			t.Errorf("empty list output = %q, want no output", r.Stdout.String())
		}
	})
}

func TestRenderVersionedNamesMarkdownList(t *testing.T) {
	references := []parser.ActionReference{
		{Owner: "sample-owner", Repo: "first-action", Ref: "v1"},
		{Raw: "./local-action", IsLocal: true},
	}
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderVersionedNames(references); err != nil {
		t.Fatal(err)
	}
	want := "\n- sample-owner/first-action@v1\n- ./local-action\n\n"
	if got := r.Stdout.String(); got != want {
		t.Errorf("Markdown output = %q, want %q", got, want)
	}

	fallback := NewStringRenderer(nil)
	fallback.Renderer.Markdown = true
	if err := fallback.Renderer.RenderVersionedNames([]*github.Label{{Name: "first"}, {Name: "second"}}); err != nil {
		t.Fatal(err)
	}
	if got := fallback.Stdout.String(); got != "\n- first\n- second\n\n" {
		t.Errorf("fallback output = %q", got)
	}
}

func TestRenderNamesExporter(t *testing.T) {
	names := []*github.Label{{Name: "first"}, {Name: "second"}}
	for _, tt := range []struct {
		name string
		call func(*Renderer) error
		want []string
	}{
		{
			name: "names",
			call: func(r *Renderer) error { return r.RenderNames(names) },
			want: []string{"first", "second"},
		},
		{
			name: "versioned names",
			call: func(r *Renderer) error {
				return r.RenderVersionedNames([]parser.ActionReference{
					{Owner: "sample-owner", Repo: "first-action", Ref: "v1"},
				})
			},
			want: []string{"sample-owner/first-action@v1"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(cmdutil.NewJSONExporter())
			r.Renderer.Markdown = true
			logs := captureLogs(t, func() {
				if err := tt.call(&r.Renderer); err != nil {
					t.Fatal(err)
				}
			})
			if strings.Contains(logs, "markdown output is not supported") {
				t.Fatalf("unexpected Markdown warning: %s", logs)
			}
			var got []string
			if err := json.Unmarshal(r.Stdout.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON output %q: %v", r.Stdout.String(), err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("exported names = %#v, want %#v", got, tt.want)
			}
		})
	}

	failure := errors.New("export failed")
	r := NewStringRenderer(failingDiffExporter{err: failure})
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderNames([]*github.Label{{Name: "first"}}); !errors.Is(err, failure) {
		t.Errorf("export error = %v, want %v", err, failure)
	}
}

func TestRenderNamesMarkdownWriteErrors(t *testing.T) {
	failure := errors.New("output failed")
	for _, tt := range []struct {
		name   string
		writer *failingTableOutput
		want   error
	}{
		{"write error", &failingTableOutput{err: failure}, failure},
		{"short write", &failingTableOutput{}, io.ErrShortWrite},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = true
			r.Renderer.IO.Out = tt.writer
			if err := r.Renderer.RenderNames([]*github.Label{{Name: "first"}}); !errors.Is(err, tt.want) {
				t.Errorf("write error = %v, want %v", err, tt.want)
			}
		})
	}
}
