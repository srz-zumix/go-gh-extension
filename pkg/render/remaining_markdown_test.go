package render

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/go-github/v93/github"
	"github.com/srz-zumix/go-gh-extension/pkg/gh"
	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
	"github.com/srz-zumix/go-gh-extension/pkg/settings"
)

func TestRenderDetailMarkdownFormats(t *testing.T) {
	request := &client.PushRuleBypassRequest{RequesterComment: github.Ptr("sample comment\n````\nlast line")}
	team := gh.Team{Child: []gh.Team{{Team: &github.Team{Slug: github.Ptr("sample-child")}}}}
	mappings := []settings.UserMapping{{Src: "sample-source", Dst: "sample-destination"}}
	permission := &github.Repository{Permissions: &github.RepositoryPermissions{Push: github.Ptr(true)}}
	failure := errors.New("export failed")
	for _, tt := range []struct {
		name    string
		render  func(*Renderer) error
		marker  string
		body    string
		exports bool
	}{
		{"environment", func(r *Renderer) error {
			return r.RenderEnvironment(&github.Environment{Name: github.Ptr("sample-env")}, []*github.DeploymentBranchPolicy{
				{Name: github.Ptr("sample/*"), Type: github.Ptr("branch")},
			})
		}, "```", "  - sample/* (branch)\n", true},
		{"bypass request", func(r *Renderer) error {
			return r.RenderPushRuleBypassRequestDetail(request)
		}, "`````", "Requester Comment: sample comment\n````\nlast line\n", true},
		{"team tree", func(r *Renderer) error {
			return r.RenderTeamTree("sample-root", team)
		}, "```", "sample-child\n", true},
		{"user mappings", func(r *Renderer) error {
			return r.RenderUserMappingsYAML(mappings)
		}, "```yaml", "dst: sample-destination\n", false},
		{"permission", func(r *Renderer) error {
			return r.RenderPermission(permission)
		}, "", "push\n", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			text := NewStringRenderer(nil)
			if err := tt.render(&text.Renderer); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(text.Stdout.String(), tt.body) {
				t.Fatalf("text output = %q, want it to contain %q", text.Stdout.String(), tt.body)
			}

			var exporter failingDiffExporter
			exporter.err = failure
			markdown := NewStringRenderer(nil)
			if !tt.exports {
				markdown = NewStringRenderer(exporter)
			}
			markdown.Renderer.Markdown = true
			if err := tt.render(&markdown.Renderer); err != nil {
				t.Fatal(err)
			}
			got := markdown.Stdout.String()
			if tt.marker == "" {
				lines := strings.Split(strings.TrimSpace(got), "\n")
				if text.Stdout.String() != tt.body || len(lines) != 3 ||
					strings.Join(markdownTestCells(lines[0]), "|") != "PERMISSION" ||
					strings.Join(markdownTestCells(lines[2]), "|") != "push" {
					t.Fatalf("permission output: text = %q, Markdown = %q", text.Stdout.String(), got)
				}
			} else {
				fence := strings.TrimSuffix(tt.marker, "yaml")
				want := "\n\n" + tt.marker + "\n" + text.Stdout.String() + fence + "\n\n"
				if got != want {
					t.Fatalf("Markdown output = %q, want %q", got, want)
				}
			}

			if tt.exports {
				r := NewStringRenderer(exporter)
				r.Renderer.Markdown = true
				if err := tt.render(&r.Renderer); !errors.Is(err, failure) || r.Stdout.Len() != 0 {
					t.Errorf("exporter precedence: error = %v, output = %q", err, r.Stdout.String())
				}
			}

			markdown.Renderer.IO.Out = &failingTableOutput{}
			if err := tt.render(&markdown.Renderer); !errors.Is(err, io.ErrShortWrite) {
				t.Errorf("short write error = %v, want %v", err, io.ErrShortWrite)
			}
		})
	}
}
