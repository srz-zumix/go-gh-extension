package cmdflags

import (
	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// AddRendererFormatFlags registers --format {json|markdown}, --jq and --template
// flags and stores the selected output configuration in options.
// The options are populated in PreRunE, so they must be read in RunE.
func AddRendererFormatFlags(cmd *cobra.Command, options *render.RendererOptions) error {
	return AddFormatFlags(cmd, options, "", []string{render.FormatMarkdown})
}
