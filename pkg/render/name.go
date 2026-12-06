package render

import (
	"io"
	"regexp"
	"strings"

	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/parser"
)

func getName(item any) string {
	return gh.GetObjectName(item)
}
func getNames(items any) []string {
	return gh.GetObjectNames(items)
}

func (r *Renderer) RenderNames(items any) error {
	names := getNames(items)
	if r.exporter != nil {
		return r.RenderExportedData(names)
	}

	if len(names) == 0 {
		return nil
	}

	if r.Markdown {
		return r.writeMarkdownNameList(names)
	}
	r.writeLine(strings.Join(names, "\n"))
	return nil
}

// RenderNamesWithSeparator renders names joined by sep in text mode and as a Markdown list otherwise.
func (r *Renderer) RenderNamesWithSeparator(items any, sep string) error {
	names := getNames(items)
	if r.exporter != nil {
		return r.RenderExportedData(names)
	}

	if len(names) == 0 {
		return nil
	}

	if r.Markdown {
		return r.writeMarkdownNameList(names)
	}
	r.writeLine(strings.Join(names, sep))
	return nil
}

// RenderVersionedNames renders versioned names (name@ref) for ActionReference slices.
// For other types, falls back to RenderNames.
func (r *Renderer) RenderVersionedNames(items any) error {
	switch v := items.(type) {
	case []parser.ActionReference:
		names := make([]string, len(v))
		for i, ref := range v {
			names[i] = ref.VersionedName()
		}
		if r.exporter != nil {
			return r.RenderExportedData(names)
		}
		if r.Markdown {
			return r.writeMarkdownNameList(names)
		}
		r.writeLine(strings.Join(names, "\n"))
	default:
		return r.RenderNames(items)
	}
	return nil
}

func (r *Renderer) writeMarkdownNameList(names []string) error {
	if len(names) == 0 {
		return nil
	}
	lines := make([]string, len(names))
	for i, name := range names {
		name = markdownCells([]string{name})[0]
		for _, character := range []string{"*", "_", "[", "]", "!", "~"} {
			name = strings.ReplaceAll(name, character, "\\"+character)
		}
		lines[i] = "- " + escapeMarkdownBlockMarker(name)
	}
	output := "\n" + strings.Join(lines, "\n") + "\n\n"
	n, err := io.WriteString(r.IO.Out, output)
	if err != nil {
		return err
	}
	if n < len(output) {
		return io.ErrShortWrite
	}
	return nil
}

// markdownOrderedListMarker matches a leading ordered list marker such as "1." or "1)".
var markdownOrderedListMarker = regexp.MustCompile(`^(\d{1,9})([.)])`)

// escapeMarkdownBlockMarker escapes a leading block-level marker (heading,
// list, setext underline, ordered list) and leading spaces so
// that the text is rendered literally inside a list item.
func escapeMarkdownBlockMarker(text string) string {
	if strings.HasPrefix(text, " ") || strings.HasPrefix(text, "\t") {
		trimmed := strings.TrimLeft(text, " \t")
		prefix := text[:len(text)-len(trimmed)]
		prefix = strings.ReplaceAll(prefix, " ", "&#32;")
		return strings.ReplaceAll(prefix, "\t", "&#9;") + trimmed
	}
	if text == "" {
		return text
	}
	switch text[0] {
	case '#', '-', '+', '=':
		return "\\" + text
	}
	return markdownOrderedListMarker.ReplaceAllString(text, "$1\\$2")
}
