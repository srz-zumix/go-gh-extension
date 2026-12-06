package render

import (
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/cli/cli/v2/pkg/iostreams"
	"github.com/google/go-github/v93/github"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/logger"
)

func TestTableWriterMarkdown(t *testing.T) {
	r := NewStringRenderer(nil)
	headers := []string{"Name | label", "Detail", "Empty"}
	row := []string{"target\\|one", "<b>literal</b>\r\nnext\rlast\nend `code`", ""}
	r.Renderer.Markdown = true
	table := r.Renderer.NewTableWriter(headers)
	table.Append(row)
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(r.Stdout.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("want header, separator and one row:\n%s", r.Stdout.String())
	}
	for _, tt := range []struct {
		line int
		want []string
	}{
		{0, []string{`Name \| label`, "Detail", "Empty"}},
		{2, []string{`target\\\|one`, "&lt;b&gt;literal&lt;/b&gt;<br>next<br>last<br>end \\`code\\`", ""}},
	} {
		if got := markdownTestCells(lines[tt.line]); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("cells = %#v, want %#v", got, tt.want)
		}
	}
	separators := markdownTestCells(lines[1])
	if len(separators) != 3 {
		t.Fatalf("separator has %d columns: %q", len(separators), lines[1])
	}
	for _, separator := range separators {
		if strings.Trim(separator, ":-") != "" || strings.Count(separator, "-") < 3 {
			t.Errorf("invalid separator: %q", separator)
		}
	}
	if !reflect.DeepEqual(headers, []string{"Name | label", "Detail", "Empty"}) ||
		!reflect.DeepEqual(row, []string{"target\\|one", "<b>literal</b>\r\nnext\rlast\nend `code`", ""}) {
		t.Fatal("caller-owned cells were modified")
	}
}

func TestMarkdownCellsLiteral(t *testing.T) {
	got := markdownCells([]string{
		"\x1b[33mrequired\x1b[0m",
		"`C:\\tmp` `<tag>`",
	})
	want := []string{"required", "\\`C:\\\\tmp\\` \\`&lt;tag&gt;\\`"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("cells = %#v, want %#v", got, want)
	}
}

func TestTableWriterMarkdownSeparatedTables(t *testing.T) {
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	first := r.Renderer.NewTableWriter([]string{"A"})
	first.Append([]string{"1"})
	if err := first.Render(); err != nil {
		t.Fatal(err)
	}
	r.Renderer.writeLine("Bypass Actors:")
	second := r.Renderer.NewTableWriter([]string{"B"})
	second.Append([]string{"2"})
	if err := second.Render(); err != nil {
		t.Fatal(err)
	}
	out := r.Stdout.String()
	if !strings.Contains(out, "\n\nBypass Actors:\n\n") {
		t.Fatalf("tables are not separated by blank lines:\n%q", out)
	}
}

func TestTableWriterMarkdownLongCells(t *testing.T) {
	r := NewStringRenderer(nil)
	header := strings.Repeat("Long header ", 12)
	detail := strings.Repeat("full detail ", 20)
	r.Renderer.Markdown = true
	table := r.Renderer.NewTableWriter([]string{header})
	table.Append([]string{detail})
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(r.Stdout.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], strings.TrimSpace(header)) ||
		!strings.Contains(lines[2], strings.TrimSpace(detail)) {
		t.Fatalf("long cells were wrapped or truncated:\n%s", r.Stdout.String())
	}
}

func TestTableWriterMarkdownHeaderOnly(t *testing.T) {
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	table := r.Renderer.NewTableWriter([]string{"Name", "Value"})
	if err := table.Render(); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(r.Stdout.String()), "\n")
	if len(lines) != 2 || !reflect.DeepEqual(markdownTestCells(lines[0]), []string{"Name", "Value"}) {
		t.Fatalf("unexpected header-only table:\n%s", r.Stdout.String())
	}
}

func TestTableWriterConfigure(t *testing.T) {
	for _, markdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "markdown"}[markdown], func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = markdown
			table := r.Renderer.NewTableWriter([]string{"Name"})
			table.Configure(func(config *tablewriter.Config) {
				config.Row.Formatting.AutoFormat = tw.On
			})
			table.Append([]string{"example"})
			if err := table.Render(); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(r.Stdout.String(), "EXAMPLE") {
				t.Fatalf("explicit Configure override was ignored:\n%s", r.Stdout.String())
			}
			if !markdown && !strings.Contains(r.Stdout.String(), "NAME") {
				t.Fatalf("default text header formatting changed:\n%s", r.Stdout.String())
			}
		})
	}
}

func TestTableWriterOutputErrors(t *testing.T) {
	failure := errors.New("output failed")
	for _, markdown := range []bool{false, true} {
		for _, tt := range []struct {
			name string
			err  error
			want error
		}{
			{"write error", failure, failure},
			{"short write", nil, io.ErrShortWrite},
		} {
			t.Run(map[bool]string{false: "text", true: "markdown"}[markdown]+"/"+tt.name, func(t *testing.T) {
				r := NewStringRenderer(nil)
				writer := &failingTableOutput{err: tt.err}
				if markdown {
					writer.skipWrites = 1
				}
				r.Renderer.IO.Out = writer
				r.Renderer.Markdown = markdown
				table := r.Renderer.NewTableWriter([]string{"Name"})
				table.Append([]string{"example"})
				if err := table.Render(); !errors.Is(err, tt.want) {
					t.Fatalf("Render() = %v, want %v", err, tt.want)
				}
				if strings.TrimSpace(writer.failedWrite) == "" {
					t.Fatalf("failure did not occur during table output: %q", writer.failedWrite)
				}
				writer.recovered = true
				table.Append([]string{"retry"})
				if err := table.Render(); !errors.Is(err, tt.want) {
					t.Errorf("Render() forgot the first failure: %v", err)
				}
			})
		}
	}
}

type failingTableOutput struct {
	err         error
	recovered   bool
	skipWrites  int
	failedWrite string
}

func (w *failingTableOutput) Fd() uintptr {
	return 0
}

func (w *failingTableOutput) Write(p []byte) (int, error) {
	if w.recovered {
		return len(p), nil
	}
	if w.skipWrites > 0 {
		w.skipWrites--
		return len(p), nil
	}
	if w.failedWrite == "" {
		w.failedWrite = string(p)
	}
	return 0, w.err
}

func markdownTestCells(line string) []string {
	var cells []string
	start := 1
	escaped := false
	for i := 1; i < len(line); i++ {
		if line[i] == '|' && !escaped {
			cells = append(cells, strings.TrimSpace(line[start:i]))
			start = i + 1
		}
		if line[i] == '\\' {
			escaped = !escaped
		} else {
			escaped = false
		}
	}
	return cells
}

func TestRendererMarkdownAppliesToBuiltInTables(t *testing.T) {
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	users := []*github.User{{Login: github.Ptr("example-user"), RoleName: github.Ptr("admin")}}
	if err := r.Renderer.RenderUserWithRole(users); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(r.Stdout.String()), "\n")
	if len(lines) != 3 || !reflect.DeepEqual(markdownTestCells(lines[2]), []string{"example-user", "admin"}) {
		t.Fatalf("built-in table was not rendered as Markdown:\n%s", r.Stdout.String())
	}
}

func TestRendererMarkdownUnsupportedWarning(t *testing.T) {
	edges := []gh.GraphEdge{{From: "example/from", To: "example/to"}}
	for _, tt := range []struct {
		name     string
		markdown bool
		exporter bool
		render   func(*Renderer) error
		wantWarn bool
	}{
		{"unsupported function warns once", true, false, func(r *Renderer) error {
			if err := r.RenderDotGraphEdge(edges); err != nil {
				return err
			}
			return r.RenderMermaidGraphEdge(edges)
		}, true},
		{"markdown disabled", false, false, func(r *Renderer) error {
			return r.RenderNames([]*github.Label{{Name: "example"}})
		}, false},
		{"exporter output", true, true, func(r *Renderer) error {
			return r.RenderNames([]*github.Label{{Name: "example"}})
		}, false},
		{"table output", true, false, func(r *Renderer) error {
			return r.RenderUserWithRole([]*github.User{{Login: github.Ptr("example-user")}})
		}, false},
		{"markdown graph", true, false, func(r *Renderer) error { return r.RenderMarkdownGraphEdge(edges) }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = tt.markdown
			if tt.exporter {
				r.Renderer.exporter = &noopExporter{}
			}
			logs := captureLogs(t, func() {
				if err := tt.render(&r.Renderer); err != nil {
					t.Fatal(err)
				}
			})
			const message = "markdown output is not supported"
			if got := strings.Count(logs, message); got != map[bool]int{false: 0, true: 1}[tt.wantWarn] {
				t.Fatalf("warning count = %d, logs:\n%s", got, logs)
			}
			if tt.wantWarn && !strings.Contains(logs, "function=RenderDotGraphEdge") {
				t.Errorf("warning does not name the render function:\n%s", logs)
			}
		})
	}
}

func renderUnsupportedMarkdownExample(r *Renderer) error {
	return r.RenderDotGraphEdge([]gh.GraphEdge{{From: "example/from", To: "example/to"}})
}

type noopExporter struct{}

func (*noopExporter) Fields() []string { return nil }

func (*noopExporter) Write(_ *iostreams.IOStreams, _ any) error { return nil }

func captureLogs(t *testing.T, f func()) string {
	t.Helper()
	file, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	stderr := os.Stderr
	os.Stderr = file
	logger.SetLogLevel(logger.LogLevelInfo)
	defer func() {
		os.Stderr = stderr
		logger.SetLogLevel(logger.LogLevelInfo)
	}()
	f()
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestNewRendererFormat(t *testing.T) {
	for _, tt := range []struct {
		format string
		want   bool
	}{
		{format: "", want: false},
		{format: "json", want: false},
		{format: FormatMarkdown, want: true},
		{format: FormatMarkdownShort, want: true},
	} {
		if got := NewRenderer(RendererOptions{Format: tt.format}).Markdown; got != tt.want {
			t.Errorf("NewRenderer(Format: %q).Markdown = %t, want %t", tt.format, got, tt.want)
		}
	}
}
