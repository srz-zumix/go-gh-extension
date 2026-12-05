package render

import (
	"html"
	"io"
	"regexp"
	"strings"

	"github.com/olekukonko/tablewriter"
	tablerenderer "github.com/olekukonko/tablewriter/renderer"
	"github.com/olekukonko/tablewriter/tw"
)

// TableWriter wraps *tablewriter.Table so that Append errors are logged
// rather than returned, eliminating per-call error checks at the call site.
// Render also returns output errors ignored by the native Markdown renderer.
type TableWriter struct {
	table    *tablewriter.Table
	renderer *Renderer
	markdown bool
	output   *tableOutputWriter
}

// Append adds a row to the table. If an error occurs it is logged and discarded.
func (s *TableWriter) Append(row []string) {
	if s.markdown {
		row = markdownCells(row)
	}
	if err := s.table.Append(row); err != nil {
		s.renderer.WriteError(err)
	}
}

// Configure allows callers to customize the underlying tablewriter.Table.
// Overriding Markdown wrapping or autoformatting defaults can break cell escaping.
func (s *TableWriter) Configure(f func(*tablewriter.Config)) {
	s.table.Configure(f)
}

// Render flushes the table to the output stream.
// A Markdown output failure is retained for the lifetime of the table.
// In Markdown mode the table is surrounded by blank lines so that following
// text or tables are not treated as continuation rows.
func (s *TableWriter) Render() error {
	if s.output != nil {
		_, _ = io.WriteString(s.output, "\n")
	}
	if err := s.table.Render(); err != nil {
		return err
	}
	if s.output != nil {
		_, _ = io.WriteString(s.output, "\n")
		return s.output.err
	}
	return nil
}

// newTableWriter creates a TableWriter with the given column headers.
// When r.Markdown is true, the table uses the Markdown renderer with escaped
// cells and no automatic wrapping.
func (r *Renderer) newTableWriter(header []string) *TableWriter {
	s := &TableWriter{renderer: r, markdown: r.Markdown}
	var table *tablewriter.Table
	if s.markdown {
		s.output = &tableOutputWriter{writer: r.IO.Out}
		table = tablewriter.NewTable(s.output, tablewriter.WithRenderer(tablerenderer.NewMarkdown()))
		table.Configure(func(config *tablewriter.Config) {
			config.Header.Formatting.AutoFormat = tw.Off
			config.Header.Formatting.AutoWrap = tw.WrapNone
			config.Row.Formatting.AutoFormat = tw.Off
			config.Row.Formatting.AutoWrap = tw.WrapNone
			config.Behavior.AutoHide = tw.Off
		})
		header = markdownCells(header)
	} else {
		table = tablewriter.NewTable(r.IO.Out)
	}
	table.Configure(func(config *tablewriter.Config) {
		config.Row.Alignment.Global = tw.AlignLeft
	})

	anyHeader := make([]any, len(header))
	for i, h := range header {
		anyHeader[i] = h
	}
	table.Header(anyHeader...)

	s.table = table
	return s
}

// ansiEscapePattern matches ANSI CSI/OSC escape sequences such as terminal colors.
var ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\\\)`)

// markdownCells escapes cells so they are rendered as literal text.
// Backticks are escaped as well, because code spans would otherwise display
// the backslash escapes and HTML entities inserted here verbatim.
func markdownCells(cells []string) []string {
	escaped := make([]string, len(cells))
	for i, cell := range cells {
		cell = ansiEscapePattern.ReplaceAllString(cell, "")
		cell = html.EscapeString(cell)
		cell = strings.ReplaceAll(cell, "\\", "\\\\")
		cell = strings.ReplaceAll(cell, "`", "\\`")
		cell = strings.ReplaceAll(cell, "|", "\\|")
		cell = strings.ReplaceAll(cell, "\r\n", "<br>")
		cell = strings.ReplaceAll(cell, "\r", "<br>")
		escaped[i] = strings.ReplaceAll(cell, "\n", "<br>")
	}
	return escaped
}

// tableOutputWriter captures failures that native renderers do not return.
type tableOutputWriter struct {
	writer io.Writer
	err    error
}

func (w *tableOutputWriter) Write(p []byte) (int, error) {
	n, err := w.writer.Write(p)
	if n < len(p) && err == nil {
		err = io.ErrShortWrite
	}
	if w.err == nil {
		w.err = err
	}
	return n, err
}
