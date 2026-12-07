package render

import "github.com/srz-zumix/go-gh-extension/pkg/gh"

// RenderRepositorySecurityFeatureStatus renders a repository security feature status as a field/value table.
func (r *Renderer) RenderRepositorySecurityFeatureStatus(status *gh.RepositorySecurityFeatureStatus) error {
	if r.exporter != nil {
		return r.RenderExportedData(status)
	}
	if status == nil {
		return nil
	}

	table := r.newTableWriter([]string{"FIELD", "VALUE"})
	table.Append([]string{"Feature", status.Feature})
	table.Append([]string{"Enabled", ToString(status.Enabled)})
	if status.Paused != nil {
		table.Append([]string{"Paused", ToString(*status.Paused)})
	}
	return table.Render()
}
