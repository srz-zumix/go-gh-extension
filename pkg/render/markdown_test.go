package render

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type shortMarkdownWriter struct{}

func (shortMarkdownWriter) Write(p []byte) (int, error) {
	return len(p) - 1, nil
}

func TestPublicWriteMarkdownCodeBlock(t *testing.T) {
	for _, tt := range []struct {
		name    string
		info    string
		content string
		want    string
	}{
		{"empty", "", "", "```\n```\n"},
		{"language and no final newline", "yaml", "name: example", "```yaml\nname: example\n```\n"},
		{"fence longer than content", "json", "```", "````json\n```\n````\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := WriteMarkdownCodeBlock(&out, tt.info, tt.content); err != nil {
				t.Fatal(err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}

	if err := WriteMarkdownCodeBlock(shortMarkdownWriter{}, "", "example"); !errors.Is(err, io.ErrShortWrite) {
		t.Errorf("short-write error = %v, want %v", err, io.ErrShortWrite)
	}
}

func TestRenderJSONCodeBlock(t *testing.T) {
	out := NewStringRenderer(nil)
	if err := out.Renderer.RenderJSONCodeBlock(map[string]string{"name": "example"}); err != nil {
		t.Fatal(err)
	}
	if got, want := out.Stdout.String(), "```json\n{\n  \"name\": \"example\"\n}\n```\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestRenderJSONCodeBlockMarshalError(t *testing.T) {
	out := NewStringRenderer(nil)
	if err := out.Renderer.RenderJSONCodeBlock(make(chan int)); err == nil {
		t.Fatal("expected JSON marshal error")
	}
	if out.Stdout.Len() != 0 {
		t.Errorf("output = %q, want no output", out.Stdout.String())
	}
}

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
		{name: "leading whitespace", value: "    *x*", want: "&#32;&#32;&#32;&#32;\\*x\\*"},
		{name: "leading tab", value: "\t- x", want: "&#9;\\- x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeMarkdownText(tt.value); got != tt.want {
				t.Errorf("EscapeMarkdownText(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestEscapeMarkdownTableCell(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "plain", value: "build and test", want: "build and test"},
		{name: "non-syntax punctuation", value: "go, self-hosted", want: "go, self-hosted"},
		{name: "line breaks", value: "a\r\nb\rc\nd", want: "a<br>b<br>c<br>d"},
		{name: "pipe and backslash", value: `a\[b]|c`, want: `a\\\[b\]\|c`},
		{name: "inline syntax", value: "*x* `c` <b> ~s~", want: "\\*x\\* \\`c\\` \\<b> \\~s\\~"},
		{name: "ansi", value: "\x1b[31mred\x1b[0m", want: "red"},
		{name: "non-ascii", value: "ビルド・テスト", want: "ビルド・テスト"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeMarkdownTableCell(tt.value); got != tt.want {
				t.Errorf("EscapeMarkdownTableCell(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}
