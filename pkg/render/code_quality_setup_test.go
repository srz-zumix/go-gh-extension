package render

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

func TestRenderCodeQualitySetupMarkdown(t *testing.T) {
	label := "runner|test <group>\n`line`\\end"
	setup := &client.CodeQualitySetup{
		State:       "configured",
		Languages:   []string{"go", "javascript"},
		RunnerType:  "self-hosted",
		RunnerLabel: &label,
		Schedule:    "weekly",
		UpdatedAt:   "2099-01-02T03:04:05Z",
	}
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true

	var err error
	logs := captureLogs(t, func() {
		err = r.Renderer.RenderCodeQualitySetup(setup)
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(logs, "markdown output is not supported") {
		t.Fatalf("unexpected Markdown warning: %s", logs)
	}

	lines := strings.Split(strings.TrimSpace(r.Stdout.String()), "\n")
	want := [][]string{
		{"FIELD", "VALUE"},
		{"State", "configured"},
		{"Languages", "go, javascript"},
		{"Runner Type", "self-hosted"},
		{"Runner Label", "runner\\|test &lt;group&gt;<br>\\`line\\`\\\\end"},
		{"Schedule", "weekly"},
		{"Updated At", "2099-01-02T03:04:05Z"},
	}
	if len(lines) != len(want)+1 {
		t.Fatalf("expected a Markdown header, separator, and %d rows:\n%s", len(want)-1, r.Stdout.String())
	}
	if got := markdownTestCells(lines[0]); !reflect.DeepEqual(got, want[0]) {
		t.Errorf("header = %#v, want %#v", got, want[0])
	}
	separator := markdownTestCells(lines[1])
	if len(separator) != 2 {
		t.Fatalf("invalid Markdown separator: %q", lines[1])
	}
	for _, cell := range separator {
		if strings.Trim(cell, ":-") != "" || strings.Count(cell, "-") < 3 {
			t.Errorf("invalid Markdown separator cell: %q", cell)
		}
	}
	for i, row := range want[1:] {
		if got := markdownTestCells(lines[i+2]); !reflect.DeepEqual(got, row) {
			t.Errorf("row %d = %#v, want %#v", i, got, row)
		}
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
}

func TestRenderCodeQualitySetupMarkdownOptionalRunnerLabel(t *testing.T) {
	empty, spaces := "", " "
	for _, tt := range []struct {
		name   string
		label  *string
		fields []string
	}{
		{"nil", nil, []string{"State", "Languages", "Runner Type", "Schedule", "Updated At"}},
		{"empty", &empty, []string{"State", "Languages", "Runner Type", "Schedule", "Updated At"}},
		{"whitespace", &spaces, []string{"State", "Languages", "Runner Type", "Runner Label", "Schedule", "Updated At"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = true
			if err := r.Renderer.RenderCodeQualitySetup(&client.CodeQualitySetup{RunnerLabel: tt.label}); err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimSpace(r.Stdout.String()), "\n")
			if len(lines) != len(tt.fields)+2 {
				t.Fatalf("unexpected number of rows:\n%s", r.Stdout.String())
			}
			for i, field := range tt.fields {
				want := []string{field, ""}
				if got := markdownTestCells(lines[i+2]); !reflect.DeepEqual(got, want) {
					t.Errorf("row %d = %#v, want %#v", i, got, want)
				}
			}
		})
	}
}

func TestRenderCodeQualitySetupText(t *testing.T) {
	label := "example-runner"
	setup := &client.CodeQualitySetup{
		State:       "configured",
		Languages:   []string{"go", "javascript"},
		RunnerType:  "self-hosted",
		RunnerLabel: &label,
		Schedule:    "weekly",
		UpdatedAt:   "2099-01-02T03:04:05Z",
	}
	r := NewStringRenderer(nil)
	if err := r.Renderer.RenderCodeQualitySetup(setup); err != nil {
		t.Fatal(err)
	}
	output := r.Stdout.String()
	if !strings.HasSuffix(output, "\n") {
		t.Fatalf("text table has no final newline: %q", output)
	}
	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	want := [][]string{
		{"FIELD", "VALUE"},
		{"State", "configured"},
		{"Languages", "go, javascript"},
		{"Runner Type", "self-hosted"},
		{"Runner Label", "example-runner"},
		{"Schedule", "weekly"},
		{"Updated At", "2099-01-02T03:04:05Z"},
	}
	if len(lines) != len(want)+3 {
		t.Fatalf("unexpected text table shape:\n%s", output)
	}
	if !strings.HasPrefix(lines[0], "\u250c") ||
		!strings.HasPrefix(lines[2], "\u251c") ||
		!strings.HasPrefix(lines[len(lines)-1], "\u2514") {
		t.Fatalf("missing text table borders:\n%s", output)
	}
	for i, row := range want {
		line := 1
		if i > 0 {
			line = i + 2
		}
		cells := strings.Split(lines[line], "\u2502")
		if len(cells) != 4 || cells[0] != "" || cells[3] != "" {
			t.Fatalf("invalid text table row: %q", lines[line])
		}
		got := []string{strings.TrimSpace(cells[1]), strings.TrimSpace(cells[2])}
		if !reflect.DeepEqual(got, row) {
			t.Errorf("row %d = %#v, want %#v", i, got, row)
		}
	}
}

func TestRenderCodeQualitySetupTextEmpty(t *testing.T) {
	r := NewStringRenderer(nil)
	if err := r.Renderer.RenderCodeQualitySetup(&client.CodeQualitySetup{}); err != nil {
		t.Fatal(err)
	}
	output := r.Stdout.String()
	for _, field := range []string{"FIELD", "VALUE", "State", "Languages", "Runner Type", "Schedule", "Updated At"} {
		if !strings.Contains(output, field) {
			t.Errorf("missing %q in text table:\n%s", field, output)
		}
	}
	if strings.Contains(output, "Runner Label") {
		t.Errorf("unexpected empty runner label:\n%s", output)
	}
}

func TestRenderCodeQualitySetupNil(t *testing.T) {
	for _, markdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "markdown"}[markdown], func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = markdown
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderCodeQualitySetup(nil)
			})
			if err != nil || r.Stdout.Len() != 0 || strings.Contains(logs, "markdown output is not supported") {
				t.Errorf("nil setup: error = %v, output = %q, logs = %q", err, r.Stdout.String(), logs)
			}
		})
	}
}

func TestRenderCodeQualitySetupExporter(t *testing.T) {
	setup := &client.CodeQualitySetup{
		State:     "configured",
		Languages: []string{"go", "javascript"},
	}
	for _, tt := range []struct {
		name  string
		setup *client.CodeQualitySetup
	}{
		{"setup", setup},
		{"nil", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(cmdutil.NewJSONExporter())
			r.Renderer.Markdown = true
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderCodeQualitySetup(tt.setup)
			})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(logs, "markdown output is not supported") {
				t.Fatalf("unexpected Markdown warning: %s", logs)
			}
			var got *client.CodeQualitySetup
			if err := json.Unmarshal(r.Stdout.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON output %q: %v", r.Stdout.String(), err)
			}
			if !reflect.DeepEqual(got, tt.setup) {
				t.Errorf("exported setup = %#v, want %#v", got, tt.setup)
			}
		})
	}

	failure := errors.New("export failed")
	r := NewStringRenderer(failingDiffExporter{err: failure})
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderCodeQualitySetup(nil); !errors.Is(err, failure) {
		t.Errorf("export error = %v, want %v", err, failure)
	}
}

func TestRenderCodeQualitySetupOutputError(t *testing.T) {
	failure := errors.New("output failed")
	for _, markdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "markdown"}[markdown], func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = markdown
			writer := &failingTableOutput{err: failure}
			if markdown {
				writer.skipWrites = 1
			}
			r.Renderer.IO.Out = writer
			if err := r.Renderer.RenderCodeQualitySetup(&client.CodeQualitySetup{}); !errors.Is(err, failure) {
				t.Errorf("output error = %v, want %v", err, failure)
			}
		})
	}
}
