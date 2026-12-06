package cmdflags

import (
	"testing"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/spf13/cobra"
	"github.com/srz-zumix/go-gh-extension/pkg/render"
)

func TestOverrideFormatFlagOptions(t *testing.T) {
	t.Run("override format flag after AddFormatFlags", func(t *testing.T) {
		cmd := &cobra.Command{
			Use: "test",
		}
		var exporter cmdutil.Exporter

		// AddFormatFlags creates a format flag with only "json" option
		cmdutil.AddFormatFlags(cmd, &exporter)

		// Override to support both json and mermaid
		if err := OverrideFormatFlagOptions(cmd, "mermaid", []string{"json", "mermaid"}); err != nil {
			t.Fatalf("OverrideFormatFlagOptions failed: %v", err)
		}

		flag := cmd.Flags().Lookup("format")
		if flag == nil {
			t.Fatal("format flag not found")
		}

		// Check default value is "mermaid"
		if flag.DefValue != "mermaid" {
			t.Errorf("DefValue = %v, want %v", flag.DefValue, "mermaid")
		}

		// Check usage contains both options
		expectedUsage := "Output format: {json|mermaid}"
		if flag.Usage != expectedUsage {
			t.Errorf("Usage = %v, want %v", flag.Usage, expectedUsage)
		}

		// Check the value is set to default
		if flag.Value.String() != "mermaid" {
			t.Errorf("Value.String() = %v, want %v", flag.Value.String(), "mermaid")
		}

		// Verify completion returns the overridden options, not just ["json"].
		// GetFlagCompletionFunc reads from cobra's internal flagCompletionFunctions map,
		// confirming the override via go:linkname took effect.
		compFunc, ok := cmd.GetFlagCompletionFunc("format")
		if !ok {
			t.Fatal("completion function not registered for format flag")
		}
		comps, _ := compFunc(cmd, nil, "")
		if len(comps) != 2 || comps[0] != "json" || comps[1] != "mermaid" {
			t.Errorf("completion returned %v, want [json mermaid]", comps)
		}
	})

	t.Run("format flag not exists", func(t *testing.T) {
		cmd := &cobra.Command{
			Use: "test",
		}

		// Should return an error when the format flag doesn't exist (i.e., AddFormatFlags was not called).
		err := OverrideFormatFlagOptions(cmd, "mermaid", []string{"json", "mermaid"})
		if err == nil {
			t.Error("expected error when format flag is not registered, got nil")
		}
	})

	t.Run("completion override failure is non-fatal", func(t *testing.T) {
		cmd := &cobra.Command{
			Use: "test",
		}
		var exporter cmdutil.Exporter
		cmdutil.AddFormatFlags(cmd, &exporter)

		originalMutex := cobraFlagCompletionMutex
		cobraFlagCompletionMutex = nil
		defer func() {
			cobraFlagCompletionMutex = originalMutex
		}()

		if err := OverrideFormatFlagOptions(cmd, "markdown", []string{"json", "markdown"}); err != nil {
			t.Fatalf("OverrideFormatFlagOptions returned an error for completion failure: %v", err)
		}

		flag := cmd.Flags().Lookup("format")
		if flag == nil || flag.DefValue != "markdown" || flag.Value.String() != "markdown" {
			t.Fatalf("format flag was not configured after completion failure: %#v", flag)
		}
	})
}

func TestFormatEnumValue_Set(t *testing.T) {
	tests := []struct {
		name      string
		options   []string
		setValue  string
		wantError bool
	}{
		{
			name:      "valid json",
			options:   []string{"json", "mermaid"},
			setValue:  "json",
			wantError: false,
		},
		{
			name:      "valid mermaid",
			options:   []string{"json", "mermaid"},
			setValue:  "mermaid",
			wantError: false,
		},
		{
			name:      "invalid value",
			options:   []string{"json", "mermaid"},
			setValue:  "invalid",
			wantError: true,
		},
		{
			name:      "empty string",
			options:   []string{"json", "mermaid"},
			setValue:  "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &formatEnumValue{
				value:   "",
				options: tt.options,
			}

			err := v.Set(tt.setValue)
			if tt.wantError {
				if err == nil {
					t.Errorf("Set(%v) expected error, got nil", tt.setValue)
				}
			} else {
				if err != nil {
					t.Errorf("Set(%v) unexpected error: %v", tt.setValue, err)
				}
				if v.String() != tt.setValue {
					t.Errorf("String() = %v, want %v", v.String(), tt.setValue)
				}
			}
		})
	}
}

func TestFormatEnumValue_String(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		expected string
	}{
		{
			name:     "json",
			value:    "json",
			expected: "json",
		},
		{
			name:     "mermaid",
			value:    "mermaid",
			expected: "mermaid",
		},
		{
			name:     "empty",
			value:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := &formatEnumValue{
				value:   tt.value,
				options: []string{"json", "mermaid"},
			}
			if got := v.String(); got != tt.expected {
				t.Errorf("String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestFormatEnumValue_Type(t *testing.T) {
	v := &formatEnumValue{
		value:   "json",
		options: []string{"json", "mermaid"},
	}
	if got := v.Type(); got != "string" {
		t.Errorf("Type() = %v, want %v", got, "string")
	}
}

func TestSetupFormatFlagWithNonJSONFormats(t *testing.T) {
	t.Run("setup with mermaid default", func(t *testing.T) {
		cmd := &cobra.Command{
			Use: "test",
			RunE: func(cmd *cobra.Command, args []string) error {
				return nil
			},
		}
		var options render.RendererOptions

		// AddFormatFlags first
		cmdutil.AddFormatFlags(cmd, &options.Exporter)
		// Then setup with non-JSON formats
		if err := SetupFormatFlagWithNonJSONFormats(cmd, &options, "mermaid", []string{"mermaid"}); err != nil {
			t.Fatalf("SetupFormatFlagWithNonJSONFormats failed: %v", err)
		}

		flag := cmd.Flags().Lookup("format")
		if flag == nil {
			t.Fatal("format flag not found")
		}

		// Check default value is "mermaid"
		if flag.DefValue != "mermaid" {
			t.Errorf("DefValue = %v, want %v", flag.DefValue, "mermaid")
		}

		// Check usage contains both options
		expectedUsage := "Output format: {json|mermaid}"
		if flag.Usage != expectedUsage {
			t.Errorf("Usage = %v, want %v", flag.Usage, expectedUsage)
		}
	})

	t.Run("exporter cleared for non-json format", func(t *testing.T) {
		cmd := &cobra.Command{
			Use: "test",
			RunE: func(cmd *cobra.Command, args []string) error {
				return nil
			},
		}
		var options render.RendererOptions

		cmdutil.AddFormatFlags(cmd, &options.Exporter)
		if err := SetupFormatFlagWithNonJSONFormats(cmd, &options, "mermaid", []string{"mermaid"}); err != nil {
			t.Fatalf("SetupFormatFlagWithNonJSONFormats failed: %v", err)
		}

		// Execute PreRunE with format=mermaid (default)
		if err := cmd.PreRunE(cmd, []string{}); err != nil {
			t.Fatalf("PreRunE failed: %v", err)
		}

		// Exporter should be nil for mermaid format
		if options.Exporter != nil {
			t.Errorf("exporter should be nil for mermaid format, got %v", options.Exporter)
		}
		if options.Format != "mermaid" {
			t.Errorf("Format = %q, want %q", options.Format, "mermaid")
		}
	})

	t.Run("jq flag error with non-json format", func(t *testing.T) {
		cmd := &cobra.Command{
			Use: "test",
			RunE: func(cmd *cobra.Command, args []string) error {
				return nil
			},
		}
		var options render.RendererOptions

		cmdutil.AddFormatFlags(cmd, &options.Exporter)
		if err := SetupFormatFlagWithNonJSONFormats(cmd, &options, "mermaid", []string{"mermaid"}); err != nil {
			t.Fatalf("SetupFormatFlagWithNonJSONFormats failed: %v", err)
		}

		// Set --jq flag
		if err := cmd.Flags().Set("jq", ".test"); err != nil {
			t.Fatalf("failed to set jq flag: %v", err)
		}

		// Execute PreRunE should fail
		err := cmd.PreRunE(cmd, []string{})
		if err == nil {
			t.Fatal("PreRunE should fail when --jq is used with non-JSON format")
		}
		expectedError := "cannot use `--jq` without specifying `--format json`"
		if err.Error() != expectedError {
			t.Errorf("error = %v, want %v", err.Error(), expectedError)
		}
	})

	t.Run("template flag error with non-json format", func(t *testing.T) {
		cmd := &cobra.Command{
			Use: "test",
			RunE: func(cmd *cobra.Command, args []string) error {
				return nil
			},
		}
		var options render.RendererOptions

		cmdutil.AddFormatFlags(cmd, &options.Exporter)
		if err := SetupFormatFlagWithNonJSONFormats(cmd, &options, "mermaid", []string{"mermaid"}); err != nil {
			t.Fatalf("SetupFormatFlagWithNonJSONFormats failed: %v", err)
		}

		// Set --template flag
		if err := cmd.Flags().Set("template", "{{.}}"); err != nil {
			t.Fatalf("failed to set template flag: %v", err)
		}

		// Execute PreRunE should fail
		err := cmd.PreRunE(cmd, []string{})
		if err == nil {
			t.Fatal("PreRunE should fail when --template is used with non-JSON format")
		}
		expectedError := "cannot use `--template` without specifying `--format json`"
		if err.Error() != expectedError {
			t.Errorf("error = %v, want %v", err.Error(), expectedError)
		}
	})

	t.Run("json format with jq allowed", func(t *testing.T) {
		cmd := &cobra.Command{
			Use: "test",
			RunE: func(cmd *cobra.Command, args []string) error {
				return nil
			},
		}
		var options render.RendererOptions

		cmdutil.AddFormatFlags(cmd, &options.Exporter)
		if err := SetupFormatFlagWithNonJSONFormats(cmd, &options, "mermaid", []string{"mermaid"}); err != nil {
			t.Fatalf("SetupFormatFlagWithNonJSONFormats failed: %v", err)
		}

		// Set format to json and jq
		if err := cmd.Flags().Set("format", "json"); err != nil {
			t.Fatalf("failed to set format flag: %v", err)
		}
		if err := cmd.Flags().Set("jq", ".test"); err != nil {
			t.Fatalf("failed to set jq flag: %v", err)
		}

		// Execute PreRunE should succeed
		if err := cmd.PreRunE(cmd, []string{}); err != nil {
			t.Errorf("PreRunE should not fail when --jq is used with --format json: %v", err)
		}

		// Exporter should not be nil for json format
		if options.Exporter == nil {
			t.Error("exporter should not be nil for json format")
		}
	})
}
