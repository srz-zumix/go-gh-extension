package cmdflags

import (
	"fmt"
	"strings"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/logger"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

// formatEnumValue implements pflag.Value for enum-constrained string flags.
type formatEnumValue struct {
	value   string
	options []string
}

func (e *formatEnumValue) Set(value string) error {
	for _, opt := range e.options {
		if opt == value {
			e.value = value
			return nil
		}
	}
	return fmt.Errorf("valid values are {%s}", strings.Join(e.options, "|"))
}

func (e *formatEnumValue) String() string {
	return e.value
}

func (e *formatEnumValue) Type() string {
	return "string"
}

// OverrideFormatFlagOptions replaces the allowed values, default, and usage of the
// "format" flag that was previously registered by cmdutil.AddFormatFlags.
// Returns an error if the "format" flag is missing. Shell-completion registration
// failures are logged as warnings and do not prevent the command from running.
// This must be called AFTER cmdutil.AddFormatFlags.
func OverrideFormatFlagOptions(cmd *cobra.Command, defaultValue string, options []string) error {
	flag := cmd.Flags().Lookup("format")
	if flag == nil {
		return fmt.Errorf("OverrideFormatFlagOptions: \"format\" flag not found; call cmdutil.AddFormatFlags before this function")
	}
	flag.Value = &formatEnumValue{value: defaultValue, options: options}
	flag.DefValue = defaultValue
	flag.Usage = fmt.Sprintf("Output format: {%s}", strings.Join(options, "|"))
	// Use GetFlagCompletionFunc (available since cobra v1.6) to detect whether a completion
	// is already registered, avoiding brittle error-string matching across cobra versions.
	// cmdutil.AddFormatFlags → StringEnumFlag registers ["json"] first, so we must override.
	compFunc := func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return options, cobra.ShellCompDirectiveNoFileComp
	}
	if cobraFlagCompletionMutex == nil || cobraFlagCompletionFunctions == nil {
		logger.Warn("failed to register format flag completion; shell completion may be unavailable", "error", "cobra completion internals are unavailable")
		return nil
	}
	if _, alreadySet := cmd.GetFlagCompletionFunc("format"); alreadySet {
		if err := overrideFlagCompletion(flag, compFunc); err != nil {
			logger.Warn("failed to override format flag completion; shell completion may be unavailable", "error", err)
		}
	} else {
		if err := cmd.RegisterFlagCompletionFunc("format", compFunc); err != nil {
			logger.Warn("failed to register format flag completion; shell completion may be unavailable", "error", err)
		}
	}
	return nil
}

// SetupFormatFlagWithNonJSONFormats configures the format flag to accept additional non-JSON formats
// and sets up PreRunE to validate --jq and --template flags are only used with JSON format.
// For a non-JSON format, PreRunE clears options.Exporter and stores the format in options.Format.
// The "json" format is automatically added to the formats list.
// This must be called AFTER cmdutil.AddFormatFlags(cmd, &options.Exporter).
func SetupFormatFlagWithNonJSONFormats(cmd *cobra.Command, options *render.RendererOptions, defaultValue string, formats []string) error {
	// Always include "json" in the formats
	allOptions := append([]string{"json"}, formats...)

	// Override the format flag options
	if err := OverrideFormatFlagOptions(cmd, defaultValue, allOptions); err != nil {
		return err
	}

	// Wrap the existing PreRunE (set by AddFormatFlags)
	oldPreRun := cmd.PreRunE
	cmd.PreRunE = func(c *cobra.Command, args []string) error {
		// Run the original PreRunE from AddFormatFlags
		if oldPreRun != nil {
			if err := oldPreRun(c, args); err != nil {
				return err
			}
		}

		// Check if format is not the JSON format
		formatFlag := c.Flags().Lookup("format")
		if formatFlag == nil {
			return nil
		}

		format := formatFlag.Value.String()
		if format != "json" {
			jqFlag := c.Flags().Lookup("jq")
			if jqFlag != nil && jqFlag.Changed {
				return fmt.Errorf("cannot use `--jq` without specifying `--format json`")
			}
			templateFlag := c.Flags().Lookup("template")
			if templateFlag != nil && templateFlag.Changed {
				return fmt.Errorf("cannot use `--template` without specifying `--format json`")
			}
			// Clear the exporter and set the export format for non-JSON formats
			options.Exporter = nil
			options.Format = format
		}

		return nil
	}
	return nil
}

// AddFormatFlags is a helper that combines cmdutil.AddFormatFlags with SetupFormatFlagWithNonJSONFormats for convenience. See those functions for details.
// It registers the "format" flag itself, so the setup cannot fail at runtime; a failure
// indicates a programming error and causes a panic.
func AddFormatFlags(cmd *cobra.Command, options *render.RendererOptions, defaultValue string, additionalFormats []string) {
	cmdutil.AddFormatFlags(cmd, &options.Exporter)
	if err := SetupFormatFlagWithNonJSONFormats(cmd, options, defaultValue, additionalFormats); err != nil {
		panic(fmt.Sprintf("AddFormatFlags: %v", err))
	}
}
