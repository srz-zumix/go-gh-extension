package render

import "strings"

// markdownPunctuation lists the ASCII punctuation characters CommonMark allows to be
// backslash-escaped.
const markdownPunctuation = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"

var markdownLineBreakReplacer = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ")

// EscapeMarkdownText makes value literal Markdown text on a single line: line breaks become
// spaces and every ASCII punctuation character is backslash-escaped, so that neither block
// markers nor inline syntax (emphasis, code spans, links, HTML, entities) are interpreted.
func EscapeMarkdownText(value string) string {
	value = markdownLineBreakReplacer.Replace(value)
	var b strings.Builder
	b.Grow(len(value))
	for _, c := range value {
		if c < 0x80 && strings.ContainsRune(markdownPunctuation, c) {
			b.WriteByte('\\')
		}
		b.WriteRune(c)
	}
	return b.String()
}
