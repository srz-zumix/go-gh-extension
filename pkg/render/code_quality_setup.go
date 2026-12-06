package render

import (
	"strings"

	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

// RenderCodeQualitySetup renders a code quality setup configuration as a field/value table.
func (r *Renderer) RenderCodeQualitySetup(setup *client.CodeQualitySetup) error {
	if r.exporter != nil {
		return r.RenderExportedData(setup)
	}
	if setup == nil {
		return nil
	}

	table := r.newTableWriter([]string{"FIELD", "VALUE"})
	table.Append([]string{"State", setup.State})
	table.Append([]string{"Languages", strings.Join(setup.Languages, ", ")})
	table.Append([]string{"Runner Type", setup.RunnerType})
	if setup.RunnerLabel != nil && *setup.RunnerLabel != "" {
		table.Append([]string{"Runner Label", *setup.RunnerLabel})
	}
	table.Append([]string{"Schedule", setup.Schedule})
	table.Append([]string{"Updated At", setup.UpdatedAt})
	return table.Render()
}
