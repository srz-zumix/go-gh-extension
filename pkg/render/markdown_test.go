package render

import "testing"

func TestEscapeMarkdownText(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "plain", value: "build and test", want: "build and test"},
		{name: "empty", value: "", want: ""},
		{name: "line breaks", value: "a\r\nb\rc\nd", want: "a b c d"},
		{name: "fence and heading", value: "```build\n# test", want: "\\`\\`\\`build \\# test"},
		{name: "inline syntax", value: "*x* [l](u) <!-- c --> &amp;", want: "\\*x\\* \\[l\\]\\(u\\) \\<\\!\\-\\- c \\-\\-\\> \\&amp\\;"},
		{name: "backslash and pipe", value: `a\b|c`, want: `a\\b\|c`},
		{name: "non-ascii", value: "ビルド・テスト", want: "ビルド・テスト"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeMarkdownText(tt.value); got != tt.want {
				t.Errorf("EscapeMarkdownText(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}
