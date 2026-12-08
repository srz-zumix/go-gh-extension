package render

import (
	"fmt"
	"strings"

	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

type ruleSuiteFieldGetter func(ruleSuite *client.RuleSuite) string
type ruleSuiteFieldGetters struct {
	Func map[string]ruleSuiteFieldGetter
}

func NewRuleSuiteFieldGetters() *ruleSuiteFieldGetters {
	return &ruleSuiteFieldGetters{
		Func: map[string]ruleSuiteFieldGetter{
			"ID": func(ruleSuite *client.RuleSuite) string {
				return ToString(ruleSuite.ID)
			},
			"ACTOR_NAME": func(ruleSuite *client.RuleSuite) string {
				return ToString(ruleSuite.ActorName)
			},
			"REF": func(ruleSuite *client.RuleSuite) string {
				if ruleSuite.Ref != nil && strings.HasPrefix(*ruleSuite.Ref, "refs/heads/") {
					return ToString((*ruleSuite.Ref)[len("refs/heads/"):])
				}
				return ToString(ruleSuite.Ref)
			},
			"RESULT": func(ruleSuite *client.RuleSuite) string {
				return ToString(ruleSuite.Result)
			},
			"EVALUATION_RESULT": func(ruleSuite *client.RuleSuite) string {
				return ToString(ruleSuite.EvaluationResult)
			},
			"EVALUATED": func(ruleSuite *client.RuleSuite) string {
				return ToString(ruleSuite.EvaluationResult)
			},
			"PUSHED_AT": func(ruleSuite *client.RuleSuite) string {
				return ToString(ruleSuite.PushedAt)
			},
			"BEFORE_SHA": func(ruleSuite *client.RuleSuite) string {
				return ToString(ruleSuite.BeforeSHA)
			},
			"AFTER_SHA": func(ruleSuite *client.RuleSuite) string {
				return ToString(ruleSuite.AfterSHA)
			},
		},
	}
}

func (u *ruleSuiteFieldGetters) GetField(ruleSuite *client.RuleSuite, field string) string {
	field = strings.ToUpper(field)
	if getter, ok := u.Func[field]; ok {
		return getter(ruleSuite)
	}
	return ""
}

// RenderRuleSuites renders rule suites in a table format with specified headers
func (r *Renderer) RenderRuleSuites(ruleSuites []*client.RuleSuite, headers []string) error {
	if r.exporter != nil {
		return r.RenderExportedData(ruleSuites)
	}

	if len(ruleSuites) == 0 {
		r.writeLine("No rule suites.")
		return nil
	}

	if len(headers) == 0 {
		headers = []string{"ID", "ACTOR_NAME", "REF", "RESULT", "EVALUATED", "PUSHED_AT"}
	}

	getter := NewRuleSuiteFieldGetters()
	table := r.newTableWriter(headers)

	for _, ruleSuite := range ruleSuites {
		row := make([]string, len(headers))
		for i, header := range headers {
			row[i] = getter.GetField(ruleSuite, header)
		}
		table.Append(row)
	}

	return table.Render()
}

// RenderRuleSuiteDetail renders detailed information about a single rule suite.
// In Markdown mode, the detail text is wrapped in a fenced code block.
func (r *Renderer) RenderRuleSuiteDetail(ruleSuite *client.RuleSuite) error {
	if r.exporter != nil {
		return r.RenderExportedData(ruleSuite)
	}

	return r.renderDetailText(func(writeLine func(string)) {
		writeLine(fmt.Sprintf("Rule Suite ID: %s", ToString(ruleSuite.ID)))
		writeLine(fmt.Sprintf("Actor: %s (ID: %s)", ToString(ruleSuite.ActorName), ToString(ruleSuite.ActorID)))
		writeLine(fmt.Sprintf("Repository: %s (ID: %s)", ToString(ruleSuite.RepositoryName), ToString(ruleSuite.RepositoryID)))
		writeLine(fmt.Sprintf("Ref: %s", ToString(ruleSuite.Ref)))
		writeLine(fmt.Sprintf("Before SHA: %s", ToString(ruleSuite.BeforeSHA)))
		writeLine(fmt.Sprintf("After SHA: %s", ToString(ruleSuite.AfterSHA)))
		writeLine(fmt.Sprintf("Result: %s", ToString(ruleSuite.Result)))
		writeLine(fmt.Sprintf("Evaluation Result: %s", ToString(ruleSuite.EvaluationResult)))
		if ruleSuite.PushedAt != nil {
			writeLine(fmt.Sprintf("Pushed At: %s", ruleSuite.PushedAt.String()))
		}

		if len(ruleSuite.RuleEvaluations) > 0 {
			writeLine("\nRule Evaluations:")
			for i, evaluation := range ruleSuite.RuleEvaluations {
				writeLine(fmt.Sprintf("  [%d] Rule Type: %s", i+1, ToString(evaluation.RuleType)))
				writeLine(fmt.Sprintf("      Result: %s", ToString(evaluation.Result)))
				writeLine(fmt.Sprintf("      Enforcement Mode: %s", ToString(evaluation.EnforcementMode)))
				if evaluation.RuleSource != nil {
					writeLine(fmt.Sprintf("      Source: %s (ID: %s, Name: %s)",
						ToString(evaluation.RuleSource.Type),
						ToString(evaluation.RuleSource.ID),
						ToString(evaluation.RuleSource.Name)))
				}
				if evaluation.Details != nil && *evaluation.Details != "" {
					writeLine(fmt.Sprintf("      Details: %s", *evaluation.Details))
				}
			}
		}
	})
}
