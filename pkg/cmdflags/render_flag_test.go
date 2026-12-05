package cmdflags

import (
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
		{name: "jq with markdown", args: []string{"--format", "markdown", "--jq", ".x"}, wantErr: "--jq"},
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
			if err := AddRendererFormatFlags(cmd, &options); err != nil {
				t.Fatal(err)
			}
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
