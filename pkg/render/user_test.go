package render

import (
	"strings"
	"testing"

	"github.com/google/go-github/v93/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderUserDetails(t *testing.T) {
	for _, test := range []struct {
		label string
		name  *string
		email *string
	}{
		{"profile available", github.Ptr("Alice Example"), github.Ptr("alice@example.com")},
		{"profile unavailable", nil, nil},
	} {
		t.Run(test.label, func(t *testing.T) {
			renderer := NewStringRenderer(nil)
			user := &github.User{
				Login:    github.Ptr("0123456789abcdef0123456789abcd_example"),
				Name:     test.name,
				Email:    test.email,
				RoleName: github.Ptr("member"),
			}
			assert.NoError(t, renderer.Renderer.RenderUserDetails([]*github.User{user}))
			output := renderer.Stdout.String()
			for _, header := range []string{"LOGIN", "NAME", "ROLE", "EMAIL", "SUSPENDED"} {
				assert.Contains(t, output, header)
			}
			assert.Contains(t, output, user.GetLogin())
			assert.Contains(t, output, "member")
			getter := NewUserFieldGetters()
			assert.Equal(t, user.GetName(), getter.GetField(user, "NAME"))
			assert.Equal(t, user.GetEmail(), getter.GetField(user, "EMAIL"))
			assert.Equal(t, "YES", getter.GetField(user, "SUSPENDED"))
			if test.name != nil {
				assert.Contains(t, output, *test.name)
				assert.Contains(t, output, *test.email)
			}
		})
	}
}

func TestRenderOutsideCollaboratorsMarkdown(t *testing.T) {
	const profileURL = "https://example.invalid/fixture-user"
	users := []*github.User{{
		Login:   github.Ptr("fixture-user"),
		HTMLURL: github.Ptr(profileURL),
		Name:    github.Ptr("Sample | Profile"),
	}}

	tests := []struct {
		name        string
		details     bool
		users       []*github.User
		wantHeaders []string
		wantRow     []string
	}{
		{
			name:        "summary",
			users:       users,
			wantHeaders: []string{"USERNAME", "URL"},
			wantRow:     []string{"fixture-user", profileURL},
		},
		{
			name:        "details",
			details:     true,
			users:       users,
			wantHeaders: []string{"LOGIN", "NAME", "EMAIL", "SUSPENDED"},
			wantRow:     []string{"fixture-user", `Sample \| Profile`, "", "NO"},
		},
		{
			name:        "empty details",
			details:     true,
			wantHeaders: []string{"LOGIN", "NAME", "EMAIL", "SUSPENDED"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := NewStringRenderer(nil)
			out.Renderer.Markdown = true
			require.NoError(t, out.Renderer.RenderOutsideCollaborators(tt.users, tt.details))

			lines := strings.Split(strings.TrimSpace(out.Stdout.String()), "\n")
			if tt.wantRow == nil {
				require.Len(t, lines, 2)
			} else {
				require.Len(t, lines, 3)
				assert.Equal(t, tt.wantRow, markdownTestCells(lines[2]))
			}
			assert.Equal(t, tt.wantHeaders, markdownTestCells(lines[0]))
		})
	}
}
