package render

import (
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cli/cli/v2/pkg/cmdutil"
	"github.com/google/go-github/v93/github"
	"github.com/srz-zumix/go-gh-extension/pkg/gh/client"
)

func TestRenderRuleSuiteDetailTextAndMarkdown(t *testing.T) {
	beforeSHA := strings.Repeat("a", 40)
	afterSHA := strings.Repeat("b", 40)
	details := "Long detail " + strings.Repeat("x", 100) + "\n```\n# literal heading\n``````\nlast  "
	ruleSuite := &client.RuleSuite{
		ID:               github.Ptr(int64(101)),
		ActorID:          github.Ptr(int64(102)),
		ActorName:        github.Ptr("sample-actor"),
		RepositoryID:     github.Ptr(int64(103)),
		RepositoryName:   github.Ptr("sample-org/sample-repo"),
		Ref:              github.Ptr("refs/heads/sample"),
		BeforeSHA:        &beforeSHA,
		AfterSHA:         &afterSHA,
		Result:           github.Ptr("fail"),
		EvaluationResult: github.Ptr("fail"),
		PushedAt:         &github.Timestamp{Time: time.Date(2099, 1, 2, 3, 4, 5, 0, time.UTC)},
		RuleEvaluations: []*client.RuleSuiteRuleEvaluation{
			{
				RuleType:        github.Ptr("required_status_checks"),
				Result:          github.Ptr("fail"),
				EnforcementMode: github.Ptr("active"),
				RuleSource: &client.RuleSuiteRuleSource{
					Type: github.Ptr("ruleset"),
					ID:   github.Ptr(int64(104)),
					Name: github.Ptr("sample-ruleset"),
				},
				Details: &details,
			},
			{
				RuleType:        github.Ptr("deletion"),
				Result:          github.Ptr("pass"),
				EnforcementMode: github.Ptr("evaluate"),
				Details:         github.Ptr(""),
			},
		},
	}
	wantText := "Rule Suite ID: 101\n" +
		"Actor: sample-actor (ID: 102)\n" +
		"Repository: sample-org/sample-repo (ID: 103)\n" +
		"Ref: refs/heads/sample\n" +
		"Before SHA: " + beforeSHA + "\n" +
		"After SHA: " + afterSHA + "\n" +
		"Result: fail\n" +
		"Evaluation Result: fail\n" +
		"Pushed At: 2099-01-02 03:04:05 +0000 UTC\n" +
		"\nRule Evaluations:\n" +
		"  [1] Rule Type: required_status_checks\n" +
		"      Result: fail\n" +
		"      Enforcement Mode: active\n" +
		"      Source: ruleset (ID: 104, Name: sample-ruleset)\n" +
		"      Details: " + details + "\n" +
		"  [2] Rule Type: deletion\n" +
		"      Result: pass\n" +
		"      Enforcement Mode: evaluate\n"

	text := NewStringRenderer(nil)
	if err := text.Renderer.RenderRuleSuiteDetail(ruleSuite); err != nil {
		t.Fatal(err)
	}
	if got := text.Stdout.String(); got != wantText {
		t.Fatalf("text output = %q, want %q", got, wantText)
	}

	markdown := NewStringRenderer(nil)
	markdown.Renderer.Markdown = true
	if _, err := markdown.Stdout.WriteString("before"); err != nil {
		t.Fatal(err)
	}
	var err error
	logs := captureLogs(t, func() {
		err = markdown.Renderer.RenderRuleSuiteDetail(ruleSuite)
	})
	if err != nil {
		t.Fatal(err)
	}
	markdown.Renderer.writeLine("after")
	wantMarkdown := "before\n\n```````\n" + wantText + "```````\n\nafter\n"
	if got := markdown.Stdout.String(); got != wantMarkdown {
		t.Fatalf("Markdown output = %q, want %q", got, wantMarkdown)
	}
	if strings.Contains(logs, "markdown output is not supported") {
		t.Fatalf("unexpected Markdown warning: %s", logs)
	}
	assertUnsupportedRendererStillWarns(t, &markdown.Renderer)
}

func TestRenderRuleSuiteDetailOptionalFields(t *testing.T) {
	wantText := "Rule Suite ID: \n" +
		"Actor:  (ID: )\n" +
		"Repository:  (ID: )\n" +
		"Ref: \n" +
		"Before SHA: \n" +
		"After SHA: \n" +
		"Result: \n" +
		"Evaluation Result: \n"
	for _, markdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "markdown"}[markdown], func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = markdown
			if err := r.Renderer.RenderRuleSuiteDetail(&client.RuleSuite{}); err != nil {
				t.Fatal(err)
			}
			want := wantText
			if markdown {
				want = "\n\n```\n" + wantText + "```\n\n"
			}
			if got := r.Stdout.String(); got != want {
				t.Errorf("output = %q, want %q", got, want)
			}
		})
	}
}

func TestRenderRuleSuiteDetailMarkdownExporter(t *testing.T) {
	for _, tt := range []struct {
		name      string
		ruleSuite *client.RuleSuite
	}{
		{"rule suite", &client.RuleSuite{
			ID: github.Ptr(int64(101)),
			RuleEvaluations: []*client.RuleSuiteRuleEvaluation{{
				RuleType: github.Ptr("deletion"),
				Details:  github.Ptr("sample detail"),
			}},
		}},
		{"nil", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(cmdutil.NewJSONExporter())
			r.Renderer.Markdown = true
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderRuleSuiteDetail(tt.ruleSuite)
			})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(logs, "markdown output is not supported") {
				t.Fatalf("unexpected Markdown warning: %s", logs)
			}
			var got *client.RuleSuite
			if err := json.Unmarshal(r.Stdout.Bytes(), &got); err != nil {
				t.Fatalf("invalid JSON output %q: %v", r.Stdout.String(), err)
			}
			if !reflect.DeepEqual(got, tt.ruleSuite) {
				t.Errorf("exported rule suite = %#v, want %#v", got, tt.ruleSuite)
			}
		})
	}
	failure := errors.New("export failed")
	r := NewStringRenderer(failingDiffExporter{err: failure})
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderRuleSuiteDetail(nil); !errors.Is(err, failure) {
		t.Errorf("export error = %v, want %v", err, failure)
	}
}

func TestRenderRuleSuiteDetailOutputErrors(t *testing.T) {
	failure := errors.New("output failed")
	for _, tt := range []struct {
		name     string
		markdown bool
		writeErr error
		wantErr  error
	}{
		{"text write error", false, failure, nil},
		{"Markdown write error", true, failure, failure},
		{"Markdown short write", true, nil, io.ErrShortWrite},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = tt.markdown
			r.Renderer.IO.Out = &failingTableOutput{err: tt.writeErr}
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderRuleSuiteDetail(&client.RuleSuite{})
			})
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("output error = %v, want %v", err, tt.wantErr)
			}
			if !tt.markdown && !strings.Contains(logs, "rendering error") {
				t.Errorf("missing text output error log: %q", logs)
			}
		})
	}
}
