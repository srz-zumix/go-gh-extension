package render

import (
	"fmt"
	"strings"

	"github.com/google/go-github/v93/github"
	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

// CodeScanningAlertFieldGetter defines a function to get a field value from a code scanning Alert.
type CodeScanningAlertFieldGetter func(alert *github.Alert) string

// CodeScanningAlertFieldGetters holds field getters for code scanning Alert table rendering.
type CodeScanningAlertFieldGetters struct {
	Func map[string]CodeScanningAlertFieldGetter
}

// NewCodeScanningAlertFieldGetters creates field getters for code scanning Alert table rendering.
func NewCodeScanningAlertFieldGetters() *CodeScanningAlertFieldGetters {
	return &CodeScanningAlertFieldGetters{
		Func: map[string]CodeScanningAlertFieldGetter{
			"NUMBER": func(alert *github.Alert) string {
				return ToString(alert.Number)
			},
			"STATE": func(alert *github.Alert) string {
				return ToString(alert.State)
			},
			"RULE": func(alert *github.Alert) string {
				if alert.Rule != nil {
					return ToString(alert.Rule.ID)
				}
				return ""
			},
			"SEVERITY": func(alert *github.Alert) string {
				if alert.Rule != nil {
					return ToString(alert.Rule.Severity)
				}
				return ""
			},
			"DESCRIPTION": func(alert *github.Alert) string {
				if alert.Rule != nil {
					return ToString(alert.Rule.Description)
				}
				return ""
			},
			"TOOL": func(alert *github.Alert) string {
				if alert.Tool != nil {
					return ToString(alert.Tool.Name)
				}
				return ""
			},
			"URL": func(alert *github.Alert) string {
				return ToString(alert.HTMLURL)
			},
			"CREATED": func(alert *github.Alert) string {
				if alert.CreatedAt != nil {
					return ToString(alert.CreatedAt)
				}
				return ""
			},
			"UPDATED": func(alert *github.Alert) string {
				if alert.UpdatedAt != nil {
					return ToString(alert.UpdatedAt)
				}
				return ""
			},
			"REPOSITORY": func(alert *github.Alert) string {
				if alert.Repository != nil {
					return ToString(alert.Repository.FullName)
				}
				return ""
			},
		},
	}
}

// GetField returns the value of the specified field for the given alert.
func (g *CodeScanningAlertFieldGetters) GetField(alert *github.Alert, field string) string {
	field = strings.ToUpper(field)
	if getter, ok := g.Func[field]; ok {
		return getter(alert)
	}
	return ""
}

// RenderCodeScanningAlerts renders a list of code scanning alerts as a table.
func (r *Renderer) RenderCodeScanningAlerts(alerts []*github.Alert, headers []string) error {
	if r.exporter != nil {
		return r.RenderExportedData(alerts)
	}
	if len(alerts) == 0 {
		r.writeLine("No code scanning alerts found.")
		return nil
	}

	if len(headers) == 0 {
		headers = []string{"Number", "State", "Severity", "Rule", "Tool", "Description"}
	}
	getter := NewCodeScanningAlertFieldGetters()
	table := r.newTableWriter(headers)
	for _, alert := range alerts {
		row := make([]string, len(headers))
		for i, header := range headers {
			row[i] = getter.GetField(alert, header)
		}
		table.Append(row)
	}
	return table.Render()
}

// RenderCodeScanningAlert renders a single code scanning alert in detail format.
func (r *Renderer) RenderCodeScanningAlert(alert *github.Alert) error {
	if r.exporter != nil {
		return r.RenderExportedData(alert)
	}
	if alert == nil {
		return nil
	}

	// label width: longest label is "Sec Severity:" (13 chars)
	const labelFmt = "%-13s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf(labelFmt, "Number:", ToString(alert.Number)))
		writeLine(fmt.Sprintf(labelFmt, "State:", ToString(alert.State)))

		if alert.Rule != nil {
			writeLine(fmt.Sprintf(labelFmt, "Rule:", ToString(alert.Rule.ID)))
			writeLine(fmt.Sprintf(labelFmt, "Severity:", ToString(alert.Rule.Severity)))
			if alert.Rule.SecuritySeverityLevel != nil {
				writeLine(fmt.Sprintf(labelFmt, "Sec Severity:", ToString(alert.Rule.SecuritySeverityLevel)))
			}
			writeLine(fmt.Sprintf(labelFmt, "Description:", ToString(alert.Rule.Description)))
		}

		if alert.Tool != nil {
			toolStr := ToString(alert.Tool.Name)
			if alert.Tool.Version != nil {
				toolStr = fmt.Sprintf("%s (%s)", toolStr, ToString(alert.Tool.Version))
			}
			writeLine(fmt.Sprintf(labelFmt, "Tool:", toolStr))
		}

		if alert.MostRecentInstance != nil {
			writeLine(fmt.Sprintf(labelFmt, "Ref:", ToString(alert.MostRecentInstance.Ref)))
			if alert.MostRecentInstance.Location != nil {
				loc := alert.MostRecentInstance.Location
				writeLine(fmt.Sprintf(labelFmt, "Location:", fmt.Sprintf("%s:%s", ToString(loc.Path), ToString(loc.StartLine))))
			}
		}

		writeLine(fmt.Sprintf(labelFmt, "URL:", ToString(alert.HTMLURL)))
		writeLine(fmt.Sprintf(labelFmt, "Created:", ToString(alert.CreatedAt)))
		writeLine(fmt.Sprintf(labelFmt, "Updated:", ToString(alert.UpdatedAt)))

		if alert.DismissedAt != nil {
			writeLine(fmt.Sprintf(labelFmt, "Dismissed:", ToString(alert.DismissedAt)))
			writeLine(fmt.Sprintf(labelFmt, "Reason:", ToString(alert.DismissedReason)))
			if alert.DismissedComment != nil {
				writeLine(fmt.Sprintf(labelFmt, "Comment:", ToString(alert.DismissedComment)))
			}
		}

		if alert.FixedAt != nil {
			writeLine(fmt.Sprintf(labelFmt, "Fixed:", ToString(alert.FixedAt)))
		}
	})
}

// RenderCodeQLDatabases renders a list of CodeQL databases as a table.
func (r *Renderer) RenderCodeQLDatabases(databases []*github.CodeQLDatabase) error {
	if r.exporter != nil {
		return r.RenderExportedData(databases)
	}
	if len(databases) == 0 {
		r.writeLine("No CodeQL databases found.")
		return nil
	}

	headers := []string{"ID", "Language", "Size", "Created", "Updated"}
	table := r.newTableWriter(headers)
	for _, db := range databases {
		row := []string{
			ToString(db.ID),
			ToString(db.Language),
			ToString(db.Size),
			ToString(db.CreatedAt),
			ToString(db.UpdatedAt),
		}
		table.Append(row)
	}
	return table.Render()
}

// RenderCodeQLDatabase renders a single CodeQL database in detail format.
func (r *Renderer) RenderCodeQLDatabase(db *github.CodeQLDatabase) error {
	if r.exporter != nil {
		return r.RenderExportedData(db)
	}
	if db == nil {
		return nil
	}

	const labelFmt = "%-13s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf(labelFmt, "ID:", ToString(db.ID)))
		writeLine(fmt.Sprintf(labelFmt, "Language:", ToString(db.Language)))
		writeLine(fmt.Sprintf(labelFmt, "Name:", ToString(db.Name)))
		writeLine(fmt.Sprintf(labelFmt, "Content Type:", ToString(db.ContentType)))
		writeLine(fmt.Sprintf(labelFmt, "Size:", ToString(db.Size)))
		if db.Uploader != nil {
			writeLine(fmt.Sprintf(labelFmt, "Uploader:", ToString(db.Uploader.Login)))
		}
		writeLine(fmt.Sprintf(labelFmt, "Created:", ToString(db.CreatedAt)))
		writeLine(fmt.Sprintf(labelFmt, "Updated:", ToString(db.UpdatedAt)))
		writeLine(fmt.Sprintf(labelFmt, "URL:", ToString(db.URL)))
	})
}

// RenderCodeScanningAnalyses renders a list of code scanning analyses as a table.
func (r *Renderer) RenderCodeScanningAnalyses(analyses []*github.ScanningAnalysis) error {
	if r.exporter != nil {
		return r.RenderExportedData(analyses)
	}
	if len(analyses) == 0 {
		r.writeLine("No code scanning analyses found.")
		return nil
	}

	headers := []string{"ID", "Ref", "Tool", "Results", "Rules", "Created"}
	table := r.newTableWriter(headers)
	for _, a := range analyses {
		toolName := ""
		if a.Tool != nil {
			toolName = ToString(a.Tool.Name)
		}
		row := []string{
			ToString(a.ID),
			ToString(a.Ref),
			toolName,
			ToString(a.ResultsCount),
			ToString(a.RulesCount),
			ToString(a.CreatedAt),
		}
		table.Append(row)
	}
	return table.Render()
}

// RenderCodeScanningAnalysis renders a single code scanning analysis in detail format.
func (r *Renderer) RenderCodeScanningAnalysis(analysis *github.ScanningAnalysis) error {
	if r.exporter != nil {
		return r.RenderExportedData(analysis)
	}
	if analysis == nil {
		return nil
	}

	const labelFmt = "%-14s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf(labelFmt, "ID:", ToString(analysis.ID)))
		writeLine(fmt.Sprintf(labelFmt, "Ref:", ToString(analysis.Ref)))
		writeLine(fmt.Sprintf(labelFmt, "Commit SHA:", ToString(analysis.CommitSHA)))
		writeLine(fmt.Sprintf(labelFmt, "Analysis Key:", ToString(analysis.AnalysisKey)))
		writeLine(fmt.Sprintf(labelFmt, "Category:", ToString(analysis.Category)))
		if analysis.Tool != nil {
			toolStr := ToString(analysis.Tool.Name)
			if analysis.Tool.Version != nil {
				toolStr = fmt.Sprintf("%s (%s)", toolStr, ToString(analysis.Tool.Version))
			}
			writeLine(fmt.Sprintf(labelFmt, "Tool:", toolStr))
		}
		writeLine(fmt.Sprintf(labelFmt, "Results:", ToString(analysis.ResultsCount)))
		writeLine(fmt.Sprintf(labelFmt, "Rules:", ToString(analysis.RulesCount)))
		writeLine(fmt.Sprintf(labelFmt, "SARIF ID:", ToString(analysis.SarifID)))
		writeLine(fmt.Sprintf(labelFmt, "Created:", ToString(analysis.CreatedAt)))
		writeLine(fmt.Sprintf(labelFmt, "Deletable:", ToString(analysis.Deletable)))
		if analysis.Warning != nil && *analysis.Warning != "" {
			writeLine(fmt.Sprintf(labelFmt, "Warning:", ToString(analysis.Warning)))
		}
		writeLine(fmt.Sprintf(labelFmt, "URL:", ToString(analysis.URL)))
	})
}

// RenderSARIFUpload renders a single SARIF upload status in detail format.
func (r *Renderer) RenderSARIFUpload(upload *github.SARIFUpload) error {
	if r.exporter != nil {
		return r.RenderExportedData(upload)
	}
	if upload == nil {
		return nil
	}

	const labelFmt = "%-14s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf(labelFmt, "Status:", ToString(upload.ProcessingStatus)))
		writeLine(fmt.Sprintf(labelFmt, "Analyses URL:", ToString(upload.AnalysesURL)))
	})
}

// RenderSARIFID renders the result of a SARIF upload.
func (r *Renderer) RenderSARIFID(sarifID *github.SarifID) error {
	if r.exporter != nil {
		return r.RenderExportedData(sarifID)
	}
	if sarifID == nil {
		return nil
	}

	const labelFmt = "%-14s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf(labelFmt, "SARIF ID:", ToString(sarifID.ID)))
		writeLine(fmt.Sprintf(labelFmt, "URL:", ToString(sarifID.URL)))
	})
}

// RenderCodeScanningAlertInstances renders a list of code scanning alert instances as a table.
func (r *Renderer) RenderCodeScanningAlertInstances(instances []*github.MostRecentInstance) error {
	if r.exporter != nil {
		return r.RenderExportedData(instances)
	}
	if len(instances) == 0 {
		r.writeLine("No code scanning alert instances found.")
		return nil
	}

	headers := []string{"Ref", "State", "Environment", "Commit SHA", "Location"}
	table := r.newTableWriter(headers)
	for _, instance := range instances {
		location := ""
		if instance.Location != nil {
			location = fmt.Sprintf("%s:%s", ToString(instance.Location.Path), ToString(instance.Location.StartLine))
		}
		row := []string{
			ToString(instance.Ref),
			ToString(instance.State),
			ToString(instance.Environment),
			ToString(instance.CommitSHA),
			location,
		}
		table.Append(row)
	}
	return table.Render()
}

// RenderDeleteAnalysis renders the result of deleting a code scanning analysis.
func (r *Renderer) RenderDeleteAnalysis(result *github.DeleteAnalysis) error {
	if r.exporter != nil {
		return r.RenderExportedData(result)
	}
	if result == nil {
		return nil
	}

	const labelFmt = "%-20s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf(labelFmt, "Next Analysis URL:", ToString(result.NextAnalysisURL)))
		writeLine(fmt.Sprintf(labelFmt, "Confirm Delete URL:", ToString(result.ConfirmDeleteURL)))
	})
}

// RenderCodeScanningDefaultSetupConfiguration renders a default setup configuration as a field/value table.
func (r *Renderer) RenderCodeScanningDefaultSetupConfiguration(config *github.DefaultSetupConfiguration) error {
	if r.exporter != nil {
		return r.RenderExportedData(config)
	}
	if config == nil {
		return nil
	}

	table := r.newTableWriter([]string{"FIELD", "VALUE"})
	table.Append([]string{"State", ToString(config.State)})
	table.Append([]string{"Languages", strings.Join(config.Languages, ", ")})
	table.Append([]string{"Query Suite", ToString(config.QuerySuite)})
	table.Append([]string{"Updated", ToString(config.UpdatedAt)})
	return table.Render()
}

// RenderUpdateCodeScanningDefaultSetupConfigurationResponse renders the response of updating
// a code scanning default setup configuration.
func (r *Renderer) RenderUpdateCodeScanningDefaultSetupConfigurationResponse(resp *github.UpdateDefaultSetupConfigurationResponse) error {
	if r.exporter != nil {
		return r.RenderExportedData(resp)
	}
	if resp == nil {
		return nil
	}

	const labelFmt = "%-10s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf(labelFmt, "Run ID:", ToString(resp.RunID)))
		writeLine(fmt.Sprintf(labelFmt, "Run URL:", ToString(resp.RunURL)))
	})
}

// RenderCodeQLVariantAnalysis renders the summary of a CodeQL variant analysis.
func (r *Renderer) RenderCodeQLVariantAnalysis(analysis *client.CodeQLVariantAnalysis) error {
	if r.exporter != nil {
		return r.RenderExportedData(analysis)
	}
	if analysis == nil {
		return nil
	}

	const labelFmt = "%-16s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf(labelFmt, "ID:", ToString(analysis.ID)))
		writeLine(fmt.Sprintf(labelFmt, "Status:", analysis.Status))
		writeLine(fmt.Sprintf(labelFmt, "Query Language:", analysis.QueryLanguage))
		if analysis.ControllerRepo != nil {
			writeLine(fmt.Sprintf(labelFmt, "Controller Repo:", ToString(analysis.ControllerRepo.FullName)))
		}
		if analysis.Actor != nil {
			writeLine(fmt.Sprintf(labelFmt, "Actor:", ToString(analysis.Actor.Login)))
		}
		if analysis.FailureReason != nil {
			writeLine(fmt.Sprintf(labelFmt, "Failure Reason:", *analysis.FailureReason))
		}
		writeLine(fmt.Sprintf(labelFmt, "Scanned Repos:", ToString(len(analysis.ScannedRepositories))))
	})
}

// RenderCodeQLVariantAnalysisRepoStatus renders the analysis status of a repository
// in a CodeQL variant analysis.
func (r *Renderer) RenderCodeQLVariantAnalysisRepoStatus(status *client.CodeQLVariantAnalysisRepoStatus) error {
	if r.exporter != nil {
		return r.RenderExportedData(status)
	}
	if status == nil {
		return nil
	}

	const labelFmt = "%-14s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		if status.Repository != nil {
			writeLine(fmt.Sprintf(labelFmt, "Repository:", ToString(status.Repository.FullName)))
		}
		writeLine(fmt.Sprintf(labelFmt, "Status:", status.AnalysisStatus))
		if status.ResultCount != nil {
			writeLine(fmt.Sprintf(labelFmt, "Results:", ToString(*status.ResultCount)))
		}
		if status.FailureMessage != nil {
			writeLine(fmt.Sprintf(labelFmt, "Failure:", *status.FailureMessage))
		}
	})
}

// RenderCodeScanningAutofix renders the status of a code scanning autofix.
func (r *Renderer) RenderCodeScanningAutofix(autofix *client.CodeScanningAutofix) error {
	if r.exporter != nil {
		return r.RenderExportedData(autofix)
	}
	if autofix == nil {
		return nil
	}

	const labelFmt = "%-12s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf(labelFmt, "Status:", autofix.Status))
		if autofix.Description != nil {
			writeLine(fmt.Sprintf(labelFmt, "Description:", *autofix.Description))
		}
		if autofix.StartedAt != nil {
			writeLine(fmt.Sprintf(labelFmt, "Started At:", *autofix.StartedAt))
		}
	})
}

// RenderCodeScanningAutofixCommit renders the result of committing a code scanning autofix.
func (r *Renderer) RenderCodeScanningAutofixCommit(commit *client.CodeScanningAutofixCommit) error {
	if r.exporter != nil {
		return r.RenderExportedData(commit)
	}
	if commit == nil {
		return nil
	}

	const labelFmt = "%-12s %s"

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf(labelFmt, "Target Ref:", commit.TargetRef))
		writeLine(fmt.Sprintf(labelFmt, "SHA:", commit.SHA))
	})
}
