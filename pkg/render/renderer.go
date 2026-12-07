package render

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/cli/cli/v2/pkg/iostreams"
	"github.com/fatih/color"
	"github.com/google/go-github/v93/github"
	"github.com/shurcooL/githubv4"
	"github.com/srz-zumix/go-gh-extension/pkg/logger"
)

type Renderer struct {
	IO    *iostreams.IOStreams
	Color bool
	// Markdown selects Markdown output for supported render functions, including tables.
	Markdown bool
	exporter cmdutil.Exporter
	// markdownWarned records that the unsupported Markdown warning was already logged.
	markdownWarned bool
}

var defaultTimeFormat = "2006-01-02 15:04:05"

var TimeFormat = defaultTimeFormat

type StringRenderer struct {
	Renderer Renderer
	Stdout   *bytes.Buffer
	Stderr   *bytes.Buffer
}

const (
	ColorFlagAlways string = "always"
	ColorFlagNever  string = "never"
	ColorFlagAuto   string = "auto"
)

var ColorFlags = []string{
	ColorFlagAlways,
	ColorFlagNever,
	ColorFlagAuto,
}

// FormatMarkdown is the RendererOptions.Format value that selects Markdown output.
const FormatMarkdown = "markdown"

// FormatMarkdownShort is the short form of FormatMarkdown.
const FormatMarkdownShort = "md"

// RendererOptions configures the output produced by a Renderer.
type RendererOptions struct {
	// Exporter writes structured data (such as JSON) instead of human-readable output when set.
	Exporter cmdutil.Exporter
	// Format selects the human-readable output format. FormatMarkdown and
	// FormatMarkdownShort render supported output as Markdown; other values keep
	// the default text output.
	Format string
}

// NewRenderer creates a new Renderer with the provided options and default IOStreams
func NewRenderer(options RendererOptions) *Renderer {
	return &Renderer{
		IO:       iostreams.System(),
		Markdown: options.Format == FormatMarkdown || options.Format == FormatMarkdownShort,
		exporter: options.Exporter,
	}
}

// NewStringRenderer creates a new StringRenderer with the provided exporter and test IOStreams
func NewStringRenderer(ex cmdutil.Exporter) *StringRenderer {
	io, _, out, errOut := iostreams.Test()
	return &StringRenderer{
		Renderer: Renderer{
			IO:       io,
			exporter: ex,
		},
		Stdout: out,
		Stderr: errOut,
	}
}

// NewFileRenderer creates a Renderer that outputs to the specified file
func NewFileRenderer(file *os.File, ex cmdutil.Exporter) *Renderer {
	io := iostreams.System()
	io.SetStdoutTTY(false)
	io.SetStderrTTY(false)
	io.Out = file
	io.SetColorEnabled(false)
	return &Renderer{
		IO:       io,
		exporter: ex,
	}
}

// SetColor sets the Color field based on the provided color flag
func (r *Renderer) SetColor(colorFlag string) {
	switch colorFlag {
	case ColorFlagAlways:
		r.Color = true
	case ColorFlagNever:
		r.Color = false
	default:
		r.Color = r.IO.ColorEnabled()
	}
}

// HasExporter reports whether an exporter has been configured.
func (r *Renderer) HasExporter() bool {
	return r.exporter != nil
}

// WriteLine writes a line to the output stream, respecting the exporter if set
func (r *Renderer) WriteLine(line string) {
	if r.exporter != nil {
		return
	}
	r.writeLine(line)
}

func (r *Renderer) writeLine(line string) {
	_, err := fmt.Fprintln(r.IO.Out, line)
	if err != nil {
		r.WriteError(err)
	}
}

// renderDetailText writes lines directly or as a Markdown code block.
// Callers must handle exporter output before invoking it.
func (r *Renderer) renderDetailText(render func(func(string))) error {
	if !r.Markdown {
		render(r.writeLine)
		return nil
	}
	var content strings.Builder
	render(func(line string) {
		content.WriteString(line)
		content.WriteByte('\n')
	})
	return r.writeMarkdownCodeBlock(content.String())
}

type markdownOutputBuffer struct {
	bytes.Buffer
	fd uintptr
}

func (b *markdownOutputBuffer) Fd() uintptr {
	return b.fd
}

func (r *Renderer) renderBufferedMarkdown(info string, render func(*Renderer) error) error {
	output := &markdownOutputBuffer{fd: r.IO.Out.Fd()}
	raw := &Renderer{IO: &iostreams.IOStreams{Out: output}, Color: r.Color}
	if err := render(raw); err != nil {
		return err
	}
	if output.Len() == 0 {
		return nil
	}
	return r.writeMarkdownCodeBlockWithInfo(output.String(), info)
}

func (r *Renderer) writeMarkdownCodeBlock(content string) error {
	return r.writeMarkdownCodeBlockWithInfo(content, "")
}

func (r *Renderer) writeMarkdownCodeBlockWithInfo(content, info string) error {
	fenceLength, run := 3, 0
	// The fence must be longer than any backtick run in the content.
	for _, c := range content {
		if c == '`' {
			run++
			if run >= fenceLength {
				fenceLength = run + 1
			}
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", fenceLength)
	if content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	block := "\n\n" + fence + info + "\n" + content + fence + "\n\n"
	n, err := io.WriteString(r.IO.Out, block)
	if err != nil {
		return err
	}
	if n < len(block) {
		return io.ErrShortWrite
	}
	return nil
}

// warnMarkdownUnsupported logs a warning, once per Renderer, when Markdown output is
// enabled but the calling render function has no Markdown representation and falls
// back to its default format. Exporter output takes precedence and is not warned about.
func (r *Renderer) warnMarkdownUnsupported() {
	if !r.Markdown || r.exporter != nil || r.markdownWarned {
		return
	}
	r.markdownWarned = true
	name := "unknown"
	if pc, _, _, ok := runtime.Caller(1); ok {
		if fn := runtime.FuncForPC(pc); fn != nil {
			name = fn.Name()[strings.LastIndex(fn.Name(), ".")+1:]
		}
	}
	logger.Warn("markdown output is not supported; rendering in the default format", "function", name)
}

// WriteError logs an error that occurred during rendering
func (r *Renderer) WriteError(err error) {
	logger.Warn("rendering error", "error", err)
}

// NewTableWriter creates a TableWriter with the given column headers.
// The table is rendered as Markdown when r.Markdown is true.
func (r *Renderer) NewTableWriter(header []string) *TableWriter {
	return r.newTableWriter(header)
}

// ToString converts various types to their string representation, handling pointers and nil values gracefully
func ToString(v any) string {
	if str, ok := v.(*string); ok {
		if str == nil {
			return ""
		}
		return *str
	} else if b, ok := v.(*bool); ok {
		if b == nil {
			return ""
		}
		return toString(*b)
	} else if i, ok := v.(*int); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*int64); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*int32); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*int8); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*int16); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*uint); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*uint64); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*uint32); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*uint8); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*uint16); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*float64); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if i, ok := v.(*float32); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if e, ok := v.(*error); ok {
		if e == nil {
			return ""
		}
		return toString(*e)
	} else if t, ok := v.(*time.Time); ok {
		if t == nil {
			return ""
		}
		return toString(*t)
	} else if t, ok := v.(*github.Timestamp); ok {
		if t == nil {
			return ""
		}
		return toString(*t)
	} else if p, ok := v.(*github.EmptyRuleParameters); ok {
		if p == nil {
			return "DISABLED"
		}
		return "ENABLED"
	} else if str, ok := v.(*githubv4.String); ok {
		if str == nil {
			return ""
		}
		return toString(*str)
	} else if s, ok := v.(*githubv4.Base64String); ok {
		if s == nil {
			return ""
		}
		return toString(*s)
	} else if b, ok := v.(*githubv4.Boolean); ok {
		if b == nil {
			return ""
		}
		return toString(*b)
	} else if id, ok := v.(*githubv4.ID); ok {
		if id == nil {
			return ""
		}
		return toString(*id)
	} else if i, ok := v.(*githubv4.Int); ok {
		if i == nil {
			return ""
		}
		return toString(*i)
	} else if f, ok := v.(*githubv4.Float); ok {
		if f == nil {
			return ""
		}
		return toString(*f)
	} else if uri, ok := v.(*githubv4.URI); ok {
		if uri == nil {
			return ""
		}
		return toString(*uri)
	} else if t, ok := v.(*githubv4.DateTime); ok {
		if t == nil {
			return ""
		}
		return toString(*t)
	} else if a, ok := v.(*any); ok {
		if a == nil {
			return ""
		}
		return toString(*a)
	}
	return toString(v)
}

func toString(v any) string {
	if str, ok := v.(string); ok {
		return str
	} else if b, ok := v.(bool); ok {
		if b {
			return "YES"
		}
		return "NO"
	} else if i, ok := v.(int); ok {
		return fmt.Sprintf("%d", i)
	} else if i, ok := v.(int64); ok {
		return fmt.Sprintf("%d", i)
	} else if i, ok := v.(int32); ok {
		return fmt.Sprintf("%d", i)
	} else if i, ok := v.(int8); ok {
		return fmt.Sprintf("%d", i)
	} else if i, ok := v.(int16); ok {
		return fmt.Sprintf("%d", i)
	} else if i, ok := v.(uint); ok {
		return fmt.Sprintf("%d", i)
	} else if i, ok := v.(uint64); ok {
		return fmt.Sprintf("%d", i)
	} else if i, ok := v.(uint32); ok {
		return fmt.Sprintf("%d", i)
	} else if i, ok := v.(uint8); ok {
		return fmt.Sprintf("%d", i)
	} else if i, ok := v.(uint16); ok {
		return fmt.Sprintf("%d", i)
	} else if f, ok := v.(float64); ok {
		return fmt.Sprintf("%f", f)
	} else if f, ok := v.(float32); ok {
		return fmt.Sprintf("%f", f)
	} else if i, ok := v.(error); ok {
		return i.Error()
	} else if t, ok := v.(time.Time); ok {
		return t.Format(TimeFormat)
	} else if t, ok := v.(github.Timestamp); ok {
		return t.Format(TimeFormat)
	} else if str, ok := v.(githubv4.String); ok {
		return string(str)
	} else if s, ok := v.(githubv4.Base64String); ok {
		return string(s)
	} else if b, ok := v.(githubv4.Boolean); ok {
		if b {
			return "YES"
		}
		return "NO"
	} else if id, ok := v.(githubv4.ID); ok {
		return fmt.Sprintf("%v", id)
	} else if i, ok := v.(githubv4.Int); ok {
		return fmt.Sprintf("%d", i)
	} else if f, ok := v.(githubv4.Float); ok {
		return fmt.Sprintf("%f", f)
	} else if uri, ok := v.(githubv4.URI); ok {
		return uri.String()
	} else if t, ok := v.(githubv4.DateTime); ok {
		return t.Format(TimeFormat)
	}
	return ""
}

// ToRGB converts a hex color code (without the leading '#') to its RGB components
func ToRGB(c string) (int, int, int, error) {
	if len(c) != 6 {
		return 0, 0, 0, fmt.Errorf("invalid color code: %s", c)
	}
	r, err := strconv.ParseInt(c[:2], 16, 32)
	if err != nil {
		return 0, 0, 0, err
	}
	g, err := strconv.ParseInt(c[2:4], 16, 32)
	if err != nil {
		return 0, 0, 0, err
	}
	b, err := strconv.ParseInt(c[4:6], 16, 32)
	if err != nil {
		return 0, 0, 0, err
	}
	return int(r), int(g), int(b), nil
}

// truncateString truncates a string to the specified length
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// GetStatusIcon returns an uncolored icon representing the check run status.
// For colored icons, use GetStatusIconColored.
func GetStatusIcon(status string) string {
	switch status {
	case "completed":
		return "✓"
	case "in_progress":
		return "●"
	case "queued":
		return "○"
	case "pending":
		return "⊙"
	case "requested":
		return "◌"
	case "waiting":
		return "⏸"
	case "expected":
		return "⋯"
	case "startup_failure", "failure":
		return "✗"
	default:
		return "?"
	}
}

// GetStatusIconColored returns a colored icon representing the check run status
func GetStatusIconColored(status string, enableColor bool) string {
	icon := GetStatusIcon(status)
	if !enableColor {
		return icon
	}

	// Apply color based on status
	switch status {
	case "completed":
		return color.GreenString(icon)
	case "in_progress":
		return color.YellowString(icon)
	case "queued", "pending", "requested", "waiting", "expected":
		return color.New(color.FgHiBlack).Sprint(icon)
	case "startup_failure", "failure":
		return color.RedString(icon)
	default:
		return icon
	}
}

// GetConclusionIcon returns an icon representing the check run conclusion
func GetConclusionIcon(conclusion string) string {
	switch conclusion {
	case "success":
		return "✓"
	case "failure":
		return "✗"
	case "neutral":
		return "○"
	case "cancelled":
		return "⊘"
	case "skipped":
		return "⊝"
	case "timed_out":
		return "⏱"
	case "action_required":
		return "⚠"
	case "stale":
		return "⊗"
	default:
		return "-"
	}
}

// GetConclusionIconColored returns a colored icon representing the check run conclusion
func GetConclusionIconColored(conclusion string, enableColor bool) string {
	icon := GetConclusionIcon(conclusion)
	if !enableColor {
		return icon
	}

	// Apply color based on conclusion
	switch conclusion {
	case "success":
		return color.GreenString(icon)
	case "failure":
		return color.RedString(icon)
	case "neutral", "skipped":
		return color.New(color.FgHiBlack).Sprint(icon)
	case "cancelled":
		return color.YellowString(icon)
	case "timed_out", "stale":
		return color.MagentaString(icon)
	case "action_required":
		return color.YellowString(icon)
	default:
		return icon
	}
}
