package render

import (
	"regexp"
	"strings"
)

// markdownPunctuation lists the ASCII punctuation characters CommonMark allows to be
// backslash-escaped.
const markdownPunctuation = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"
const markdownTablePunctuation = "\\`*_[]<&~|"

var (
	ansiEscapePattern             = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)
	markdownLineBreakReplacer     = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ")
	markdownCellLineBreakReplacer = strings.NewReplacer("\r\n", "<br>", "\r", "<br>", "\n", "<br>")
)

// EscapeMarkdownText makes value literal Markdown text on a single line: line breaks become
// spaces and every ASCII punctuation character is backslash-escaped, so that neither block
// markers nor inline syntax (emphasis, code spans, links, HTML, entities) are interpreted.
// Leading spaces and tabs are encoded as character references so the line does not become
// an indented code block.
func EscapeMarkdownText(value string) string {
	value = escapeMarkdownPunctuation(markdownLineBreakReplacer.Replace(value), markdownPunctuation)
	trimmed := strings.TrimLeft(value, " \t")
	if len(trimmed) == len(value) {
		return value
	}
	prefix := value[:len(value)-len(trimmed)]
	prefix = strings.ReplaceAll(prefix, " ", "&#32;")
	return strings.ReplaceAll(prefix, "\t", "&#9;") + trimmed
}

// EscapeMarkdownTableCell makes value literal text inside a single Markdown table cell:
// ANSI escape sequences are removed, inline Markdown syntax and table pipes are escaped,
// and line breaks become <br>.
func EscapeMarkdownTableCell(value string) string {
	value = escapeMarkdownPunctuation(ansiEscapePattern.ReplaceAllString(value, ""), markdownTablePunctuation)
	// Replace line breaks after escaping so the inserted <br> tags are not escaped.
	return markdownCellLineBreakReplacer.Replace(value)
}

func escapeMarkdownPunctuation(value, punctuation string) string {
	var b strings.Builder
	b.Grow(len(value))
	for _, c := range value {
		if c < 0x80 && strings.ContainsRune(punctuation, c) {
			b.WriteByte('\\')
		}
		b.WriteRune(c)
	}
	return b.String()
}
