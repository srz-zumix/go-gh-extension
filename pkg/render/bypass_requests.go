package render

import (
	"fmt"
	"strings"

	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

type pushRuleBypassRequestFieldGetter func(request *client.PushRuleBypassRequest) string
type pushRuleBypassRequestFieldGetters struct {
	Func map[string]pushRuleBypassRequestFieldGetter
}

// NewPushRuleBypassRequestFieldGetters returns field getters for push rule bypass request tables.
func NewPushRuleBypassRequestFieldGetters() *pushRuleBypassRequestFieldGetters {
	return &pushRuleBypassRequestFieldGetters{
		Func: map[string]pushRuleBypassRequestFieldGetter{
			"ID": func(request *client.PushRuleBypassRequest) string {
				return ToString(request.ID)
			},
			"NUMBER": func(request *client.PushRuleBypassRequest) string {
				return ToString(request.Number)
			},
			"REPOSITORY": func(request *client.PushRuleBypassRequest) string {
				if request.Repository == nil {
					return ""
				}
				if request.Repository.FullName != nil {
					return *request.Repository.FullName
				}
				return ToString(request.Repository.Name)
			},
			"ORGANIZATION": func(request *client.PushRuleBypassRequest) string {
				if request.Organization == nil {
					return ""
				}
				return ToString(request.Organization.Name)
			},
			"REQUESTER": func(request *client.PushRuleBypassRequest) string {
				if request.Requester == nil {
					return ""
				}
				return ToString(request.Requester.ActorName)
			},
			"STATUS": func(request *client.PushRuleBypassRequest) string {
				return ToString(request.Status)
			},
			"RULESETS": func(request *client.PushRuleBypassRequest) string {
				names := []string{}
				seen := map[string]bool{}
				for _, d := range request.Data {
					if d == nil || d.RulesetName == nil || seen[*d.RulesetName] {
						continue
					}
					seen[*d.RulesetName] = true
					names = append(names, *d.RulesetName)
				}
				return strings.Join(names, ",")
			},
			"RESOURCE_IDENTIFIER": func(request *client.PushRuleBypassRequest) string {
				return ToString(request.ResourceIdentifier)
			},
			"CREATED_AT": func(request *client.PushRuleBypassRequest) string {
				return ToString(request.CreatedAt)
			},
			"EXPIRES_AT": func(request *client.PushRuleBypassRequest) string {
				return ToString(request.ExpiresAt)
			},
			"URL": func(request *client.PushRuleBypassRequest) string {
				return ToString(request.HTMLURL)
			},
		},
	}
}

func (u *pushRuleBypassRequestFieldGetters) GetField(request *client.PushRuleBypassRequest, field string) string {
	field = strings.ToUpper(field)
	if getter, ok := u.Func[field]; ok {
		return getter(request)
	}
	return ""
}

// RenderPushRuleBypassRequests renders push rule bypass requests in a table format with specified headers.
func (r *Renderer) RenderPushRuleBypassRequests(requests []*client.PushRuleBypassRequest, headers []string) error {
	if r.exporter != nil {
		return r.RenderExportedData(requests)
	}

	if len(requests) == 0 {
		r.writeLine("No bypass requests.")
		return nil
	}

	if len(headers) == 0 {
		headers = []string{"NUMBER", "REPOSITORY", "REQUESTER", "STATUS", "RULESETS", "CREATED_AT", "EXPIRES_AT"}
	}

	getter := NewPushRuleBypassRequestFieldGetters()
	table := r.newTableWriter(headers)
	for _, request := range requests {
		row := make([]string, len(headers))
		for i, header := range headers {
			row[i] = getter.GetField(request, header)
		}
		table.Append(row)
	}
	return table.Render()
}

// RenderPushRuleBypassRequestDetail renders detailed information about a single push rule bypass request.
func (r *Renderer) RenderPushRuleBypassRequestDetail(request *client.PushRuleBypassRequest) error {
	if r.exporter != nil {
		return r.RenderExportedData(request)
	}
	if request == nil {
		return nil
	}
	if r.Markdown {
		return r.renderBufferedMarkdown("", func(raw *Renderer) error {
			return raw.RenderPushRuleBypassRequestDetail(request)
		})
	}

	getter := NewPushRuleBypassRequestFieldGetters()
	r.writeLine(fmt.Sprintf("Bypass Request Number: %s (ID: %s)", ToString(request.Number), ToString(request.ID)))
	r.writeLine(fmt.Sprintf("Repository: %s", getter.GetField(request, "REPOSITORY")))
	if request.Requester != nil {
		r.writeLine(fmt.Sprintf("Requester: %s (ID: %s)", ToString(request.Requester.ActorName), ToString(request.Requester.ActorID)))
	}
	r.writeLine(fmt.Sprintf("Status: %s", ToString(request.Status)))
	r.writeLine(fmt.Sprintf("Request Type: %s", ToString(request.RequestType)))
	r.writeLine(fmt.Sprintf("Resource Identifier: %s", ToString(request.ResourceIdentifier)))
	if request.RequesterComment != nil && *request.RequesterComment != "" {
		r.writeLine(fmt.Sprintf("Requester Comment: %s", *request.RequesterComment))
	}
	r.writeLine(fmt.Sprintf("Created At: %s", ToString(request.CreatedAt)))
	r.writeLine(fmt.Sprintf("Expires At: %s", ToString(request.ExpiresAt)))
	r.writeLine(fmt.Sprintf("URL: %s", ToString(request.HTMLURL)))

	if len(request.Data) > 0 {
		r.writeLine("\nViolated Rules:")
		for i, d := range request.Data {
			if d == nil {
				continue
			}
			r.writeLine(fmt.Sprintf("  [%d] Ruleset: %s (ID: %s)", i+1, ToString(d.RulesetName), ToString(d.RulesetID)))
			r.writeLine(fmt.Sprintf("      Rule Type: %s", ToString(d.RuleType)))
			r.writeLine(fmt.Sprintf("      Total Violations: %s", ToString(d.TotalViolations)))
		}
	}

	if len(request.Responses) > 0 {
		r.writeLine("\nResponses:")
		for i, resp := range request.Responses {
			if resp == nil {
				continue
			}
			reviewer := ""
			if resp.Reviewer != nil {
				reviewer = ToString(resp.Reviewer.ActorName)
			}
			r.writeLine(fmt.Sprintf("  [%d] Reviewer: %s", i+1, reviewer))
			r.writeLine(fmt.Sprintf("      Status: %s", ToString(resp.Status)))
			r.writeLine(fmt.Sprintf("      Created At: %s", ToString(resp.CreatedAt)))
		}
	}
	return nil
}
