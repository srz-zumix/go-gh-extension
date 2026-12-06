package cmdflags

import (
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func TestAddRendererFormatFlags(t *testing.T) {
	for _, tt := range []struct {
		name         string
		args         []string
		wantExporter bool
		wantFormat   string
		wantErr      string
	}{
		{name: "default", args: nil},
		{name: "json", args: []string{"--format", "json"}, wantExporter: true},
		{name: "markdown", args: []string{"--format", "markdown"}, wantFormat: render.FormatMarkdown},
		{name: "md", args: []string{"--format", "md"}, wantFormat: render.FormatMarkdownShort},
		{name: "jq with markdown", args: []string{"--format", "markdown", "--jq", ".x"}, wantErr: "--jq"},
		{name: "jq with md", args: []string{"--format", "md", "--jq", ".x"}, wantErr: "--jq"},
		{name: "template with md", args: []string{"--format", "md", "--template", "{{.}}"}, wantErr: "--template"},
		{name: "template without format", args: []string{"--template", "{{.}}"}, wantErr: "--template"},
		{name: "invalid format", args: []string{"--format", "csv"}, wantErr: "valid values"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var options render.RendererOptions
			ran := false
			cmd := &cobra.Command{
				Use: "test",
				RunE: func(*cobra.Command, []string) error {
					ran = true
					return nil
				},
			}
			AddRendererFormatFlags(cmd, &options)
			cmd.SetArgs(tt.args)
			cmd.SilenceErrors = true
			cmd.SilenceUsage = true
			err := cmd.Execute()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Execute() error = %v, want containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !ran {
				t.Fatal("RunE was not called")
			}
			if (options.Exporter != nil) != tt.wantExporter || options.Format != tt.wantFormat {
				t.Errorf("options = {Exporter: %v, Format: %q}, want {Exporter: %t, Format: %q}",
					options.Exporter != nil, options.Format, tt.wantExporter, tt.wantFormat)
			}
		})
	}
}

func TestAddRendererFormatFlagsMarkdownAliasOutput(t *testing.T) {
	var options render.RendererOptions
	output := render.NewStringRenderer(nil)
	cmd := &cobra.Command{
		Use: "test",
		RunE: func(*cobra.Command, []string) error {
			r := render.NewRenderer(options)
			r.IO = output.Renderer.IO
			table := r.NewTableWriter([]string{"Name"})
			table.Append([]string{"example"})
			return table.Render()
		},
	}
	AddRendererFormatFlags(cmd, &options)
	if flag := cmd.Flags().Lookup("format"); flag == nil || !strings.Contains(flag.Usage, "|md}") {
		t.Fatalf("format help does not include md: %#v", flag)
	}
	completion, ok := cmd.GetFlagCompletionFunc("format")
	if !ok {
		t.Fatal("format completion is not registered")
	}
	completions, _ := completion(cmd, nil, "")
	if !slices.Contains(completions, "md") {
		t.Fatalf("format completion does not include md: %v", completions)
	}
	cmd.SetArgs([]string{"--format", "md"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	got := output.Stdout.String()
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 3 ||
		strings.TrimSpace(strings.Trim(lines[0], "|")) != "Name" ||
		strings.Trim(lines[1], "|:- ") != "" ||
		strings.Count(lines[1], "-") < 3 ||
		strings.TrimSpace(strings.Trim(lines[2], "|")) != "example" {
		t.Fatalf("output is not a Markdown table: %q", got)
	}
}
