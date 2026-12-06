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

func TestRenderCodeScanningDetails(t *testing.T) {
	timestamp := &github.Timestamp{Time: time.Date(2099, 1, 2, 3, 4, 5, 0, time.UTC)}
	description := strings.Repeat("long value ", 12) + "\n```\n# not a heading\n``````\nlast  "
	sha := strings.Repeat("a", 40)

	t.Run("alert", func(t *testing.T) {
		alert := &github.Alert{
			Number: github.Ptr(7),
			State:  github.Ptr("dismissed"),
			Rule: &github.Rule{
				ID:                    github.Ptr("sample-rule"),
				Severity:              github.Ptr("high"),
				SecuritySeverityLevel: github.Ptr("critical"),
				Description:           github.Ptr(description),
			},
			Tool: &github.Tool{Name: github.Ptr("sample-tool"), Version: github.Ptr("1.2.3")},
			MostRecentInstance: &github.MostRecentInstance{
				Ref:      github.Ptr("refs/heads/example"),
				Location: &github.Location{Path: github.Ptr("src/main.go"), StartLine: github.Ptr(12)},
			},
			HTMLURL:          github.Ptr("https://example.invalid/alerts/7"),
			CreatedAt:        timestamp,
			UpdatedAt:        timestamp,
			DismissedAt:      timestamp,
			DismissedReason:  github.Ptr("false positive"),
			DismissedComment: github.Ptr("sample comment"),
			FixedAt:          timestamp,
		}
		want := "Number:       7\n" +
			"State:        dismissed\n" +
			"Rule:         sample-rule\n" +
			"Severity:     high\n" +
			"Sec Severity: critical\n" +
			"Description:  " + description + "\n" +
			"Tool:         sample-tool (1.2.3)\n" +
			"Ref:          refs/heads/example\n" +
			"Location:     src/main.go:12\n" +
			"URL:          https://example.invalid/alerts/7\n" +
			"Created:      2099-01-02 03:04:05\n" +
			"Updated:      2099-01-02 03:04:05\n" +
			"Dismissed:    2099-01-02 03:04:05\n" +
			"Reason:       false positive\n" +
			"Comment:      sample comment\n" +
			"Fixed:        2099-01-02 03:04:05\n"
		assertCodeScanningDetail(t, alert, (*Renderer).RenderCodeScanningAlert, want, "```````")
	})

	t.Run("database", func(t *testing.T) {
		db := &github.CodeQLDatabase{
			ID:          github.Ptr(int64(7)),
			Language:    github.Ptr("go"),
			Name:        github.Ptr("example-db"),
			ContentType: github.Ptr("application/zip"),
			Size:        github.Ptr(int64(128)),
			Uploader:    &github.User{Login: github.Ptr("sample-user")},
			CreatedAt:   timestamp,
			UpdatedAt:   timestamp,
			URL:         github.Ptr("https://example.invalid/databases/go"),
		}
		want := "ID:           7\n" +
			"Language:     go\n" +
			"Name:         example-db\n" +
			"Content Type: application/zip\n" +
			"Size:         128\n" +
			"Uploader:     sample-user\n" +
			"Created:      2099-01-02 03:04:05\n" +
			"Updated:      2099-01-02 03:04:05\n" +
			"URL:          https://example.invalid/databases/go\n"
		assertCodeScanningDetail(t, db, (*Renderer).RenderCodeQLDatabase, want, "```")
	})

	t.Run("analysis", func(t *testing.T) {
		analysis := &github.ScanningAnalysis{
			ID:           github.Ptr(int64(7)),
			Ref:          github.Ptr("refs/heads/example"),
			CommitSHA:    github.Ptr(sha),
			AnalysisKey:  github.Ptr("sample-analysis"),
			Category:     github.Ptr("sample-category"),
			Tool:         &github.Tool{Name: github.Ptr("sample-tool"), Version: github.Ptr("1.2.3")},
			ResultsCount: github.Ptr(3),
			RulesCount:   github.Ptr(2),
			SarifID:      github.Ptr("sample-sarif-id"),
			CreatedAt:    timestamp,
			Deletable:    github.Ptr(true),
			Warning:      github.Ptr("sample warning"),
			URL:          github.Ptr("https://example.invalid/analyses/7"),
		}
		want := "ID:            7\n" +
			"Ref:           refs/heads/example\n" +
			"Commit SHA:    " + sha + "\n" +
			"Analysis Key:  sample-analysis\n" +
			"Category:      sample-category\n" +
			"Tool:          sample-tool (1.2.3)\n" +
			"Results:       3\n" +
			"Rules:         2\n" +
			"SARIF ID:      sample-sarif-id\n" +
			"Created:       2099-01-02 03:04:05\n" +
			"Deletable:     YES\n" +
			"Warning:       sample warning\n" +
			"URL:           https://example.invalid/analyses/7\n"
		assertCodeScanningDetail(t, analysis, (*Renderer).RenderCodeScanningAnalysis, want, "```")
	})

	t.Run("sarif upload", func(t *testing.T) {
		upload := &github.SARIFUpload{
			ProcessingStatus: github.Ptr("complete"),
			AnalysesURL:      github.Ptr("https://example.invalid/analyses"),
		}
		want := "Status:        complete\n" +
			"Analyses URL:  https://example.invalid/analyses\n"
		assertCodeScanningDetail(t, upload, (*Renderer).RenderSARIFUpload, want, "```")
	})

	t.Run("sarif id", func(t *testing.T) {
		id := &github.SarifID{
			ID:  github.Ptr("sample-sarif-id"),
			URL: github.Ptr("https://example.invalid/sarifs/sample"),
		}
		want := "SARIF ID:      sample-sarif-id\n" +
			"URL:           https://example.invalid/sarifs/sample\n"
		assertCodeScanningDetail(t, id, (*Renderer).RenderSARIFID, want, "```")
	})

	t.Run("deleted analysis", func(t *testing.T) {
		result := &github.DeleteAnalysis{
			NextAnalysisURL:  github.Ptr("https://example.invalid/analyses/8"),
			ConfirmDeleteURL: github.Ptr("https://example.invalid/analyses/7/confirm"),
		}
		want := "Next Analysis URL:   https://example.invalid/analyses/8\n" +
			"Confirm Delete URL:  https://example.invalid/analyses/7/confirm\n"
		assertCodeScanningDetail(t, result, (*Renderer).RenderDeleteAnalysis, want, "```")
	})

	t.Run("default setup update response", func(t *testing.T) {
		response := &github.UpdateDefaultSetupConfigurationResponse{
			RunID:  github.Ptr(int64(7)),
			RunURL: github.Ptr("https://example.invalid/runs/7"),
		}
		want := "Run ID:    7\n" +
			"Run URL:   https://example.invalid/runs/7\n"
		assertCodeScanningDetail(t, response, (*Renderer).RenderUpdateCodeScanningDefaultSetupConfigurationResponse, want, "```")
	})

	t.Run("variant analysis", func(t *testing.T) {
		analysis := &client.CodeQLVariantAnalysis{
			ID:             7,
			Status:         "failed",
			QueryLanguage:  "go",
			QueryPackURL:   "https://example.invalid/query-pack",
			ControllerRepo: &github.Repository{FullName: github.Ptr("sample-owner/sample-repo")},
			Actor:          &github.User{Login: github.Ptr("sample-user")},
			FailureReason:  github.Ptr("sample failure"),
			ScannedRepositories: []client.CodeQLVariantAnalysisScannedRepository{
				{AnalysisStatus: "succeeded"},
				{AnalysisStatus: "failed"},
			},
		}
		want := "ID:              7\n" +
			"Status:          failed\n" +
			"Query Language:  go\n" +
			"Controller Repo: sample-owner/sample-repo\n" +
			"Actor:           sample-user\n" +
			"Failure Reason:  sample failure\n" +
			"Scanned Repos:   2\n"
		assertCodeScanningDetail(t, analysis, (*Renderer).RenderCodeQLVariantAnalysis, want, "```")
	})

	t.Run("variant repository status", func(t *testing.T) {
		status := &client.CodeQLVariantAnalysisRepoStatus{
			Repository:     &github.Repository{FullName: github.Ptr("sample-owner/sample-repo")},
			AnalysisStatus: "failed",
			ResultCount:    github.Ptr(3),
			FailureMessage: github.Ptr("sample failure\nsecond line"),
		}
		want := "Repository:    sample-owner/sample-repo\n" +
			"Status:        failed\n" +
			"Results:       3\n" +
			"Failure:       sample failure\nsecond line\n"
		assertCodeScanningDetail(t, status, (*Renderer).RenderCodeQLVariantAnalysisRepoStatus, want, "```")
	})

	t.Run("autofix", func(t *testing.T) {
		autofix := &client.CodeScanningAutofix{
			Status:      "success",
			Description: github.Ptr("sample fix"),
			StartedAt:   github.Ptr("2099-01-02T03:04:05Z"),
		}
		want := "Status:      success\n" +
			"Description: sample fix\n" +
			"Started At:  2099-01-02T03:04:05Z\n"
		assertCodeScanningDetail(t, autofix, (*Renderer).RenderCodeScanningAutofix, want, "```")
	})

	t.Run("autofix commit", func(t *testing.T) {
		ref := "refs/heads/" + strings.Repeat("branch-", 18) + "example"
		commit := &client.CodeScanningAutofixCommit{TargetRef: ref, SHA: sha}
		want := "Target Ref:  " + ref + "\n" +
			"SHA:         " + sha + "\n"
		assertCodeScanningDetail(t, commit, (*Renderer).RenderCodeScanningAutofixCommit, want, "```")
	})
}

func assertCodeScanningDetail[T any](t *testing.T, value *T, render func(*Renderer, *T) error, wantText, fence string) {
	t.Helper()
	t.Run("text", func(t *testing.T) {
		r := NewStringRenderer(nil)
		if err := render(&r.Renderer, value); err != nil {
			t.Fatal(err)
		}
		if got := r.Stdout.String(); got != wantText {
			t.Fatalf("text output = %q, want %q", got, wantText)
		}
	})
	t.Run("markdown", func(t *testing.T) {
		r := NewStringRenderer(nil)
		r.Renderer.Markdown = true
		if _, err := r.Stdout.WriteString("before"); err != nil {
			t.Fatal(err)
		}
		var err error
		logs := captureLogs(t, func() {
			err = render(&r.Renderer, value)
		})
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(logs, "markdown output is not supported") {
			t.Fatalf("unexpected Markdown warning: %s", logs)
		}
		r.Renderer.writeLine("after")
		want := "before\n\n" + fence + "\n" + wantText + fence + "\n\nafter\n"
		if got := r.Stdout.String(); got != want {
			t.Fatalf("Markdown output = %q, want %q", got, want)
		}
		assertUnsupportedRendererStillWarns(t, &r.Renderer)
	})
	failure := errors.New("output failed")
	for _, tt := range []struct {
		name     string
		writeErr error
		wantErr  error
	}{
		{"write error", failure, failure},
		{"short write", nil, io.ErrShortWrite},
	} {
		t.Run("markdown/"+tt.name, func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = true
			r.Renderer.IO.Out = &failingTableOutput{err: tt.writeErr}
			if err := render(&r.Renderer, value); !errors.Is(err, tt.wantErr) {
				t.Errorf("output error = %v, want %v", err, tt.wantErr)
			}
		})
	}
	assertCodeScanningNilAndExporter(t, value, render)
}

func assertCodeScanningNilAndExporter[T any](t *testing.T, value *T, render func(*Renderer, *T) error) {
	t.Helper()
	for _, markdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "nil/text", true: "nil/markdown"}[markdown], func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = markdown
			var err error
			logs := captureLogs(t, func() {
				err = render(&r.Renderer, nil)
			})
			if err != nil || r.Stdout.Len() != 0 || strings.Contains(logs, "markdown output is not supported") {
				t.Errorf("nil input: error = %v, output = %q, logs = %q", err, r.Stdout.String(), logs)
			}
		})
	}
	for _, tt := range []struct {
		name  string
		value *T
	}{
		{"value", value},
		{"nil", nil},
	} {
		t.Run("exporter/"+tt.name, func(t *testing.T) {
			r := NewStringRenderer(cmdutil.NewJSONExporter())
			r.Renderer.Markdown = true
			var err error
			logs := captureLogs(t, func() {
				err = render(&r.Renderer, tt.value)
			})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(logs, "markdown output is not supported") {
				t.Fatalf("unexpected Markdown warning: %s", logs)
			}
			expectedJSON, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}
			var got, want any
			if err := json.Unmarshal(r.Stdout.Bytes(), &got); err != nil {
				t.Fatalf("invalid exported JSON %q: %v", r.Stdout.String(), err)
			}
			if err := json.Unmarshal(expectedJSON, &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("exported JSON = %#v, want %#v", got, want)
			}
		})
	}
	t.Run("exporter/error", func(t *testing.T) {
		failure := errors.New("export failed")
		r := NewStringRenderer(failingDiffExporter{err: failure})
		r.Renderer.Markdown = true
		if err := render(&r.Renderer, nil); !errors.Is(err, failure) {
			t.Errorf("export error = %v, want %v", err, failure)
		}
	})
}

func assertUnsupportedRendererStillWarns(t *testing.T, r *Renderer) {
	t.Helper()
	var err error
	logs := captureLogs(t, func() {
		err = renderUnsupportedMarkdownExample(r)
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs, "markdown output is not supported") || !strings.Contains(logs, "function=RenderDotGraphEdge") {
		t.Fatalf("subsequent unsupported renderer did not warn: %s", logs)
	}
}

func TestRenderCodeScanningDefaultSetupConfiguration(t *testing.T) {
	config := &github.DefaultSetupConfiguration{
		State:      github.Ptr("configured"),
		Languages:  []string{"go", "javascript"},
		QuerySuite: github.Ptr("default"),
		UpdatedAt:  &github.Timestamp{Time: time.Date(2099, 1, 2, 3, 4, 5, 0, time.UTC)},
	}
	want := [][]string{
		{"FIELD", "VALUE"},
		{"State", "configured"},
		{"Languages", "go, javascript"},
		{"Query Suite", "default"},
		{"Updated", "2099-01-02 03:04:05"},
	}
	for _, markdown := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "markdown"}[markdown], func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = markdown
			var err error
			logs := captureLogs(t, func() {
				err = r.Renderer.RenderCodeScanningDefaultSetupConfiguration(config)
			})
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(logs, "markdown output is not supported") {
				t.Fatalf("unexpected Markdown warning: %s", logs)
			}
			assertCodeScanningSetupTable(t, r.Stdout.String(), markdown, want)
			if markdown {
				assertUnsupportedRendererStillWarns(t, &r.Renderer)
			}
		})
	}
	t.Run("empty values", func(t *testing.T) {
		r := NewStringRenderer(nil)
		r.Renderer.Markdown = true
		if err := r.Renderer.RenderCodeScanningDefaultSetupConfiguration(&github.DefaultSetupConfiguration{}); err != nil {
			t.Fatal(err)
		}
		assertCodeScanningSetupTable(t, r.Stdout.String(), true, [][]string{
			{"FIELD", "VALUE"},
			{"State", ""},
			{"Languages", ""},
			{"Query Suite", ""},
			{"Updated", ""},
		})
	})
	for _, markdown := range []bool{false, true} {
		for _, shortWrite := range []bool{false, true} {
			name := map[bool]string{false: "text", true: "markdown"}[markdown] + "/" +
				map[bool]string{false: "write error", true: "short write"}[shortWrite]
			t.Run(name, func(t *testing.T) {
				failure := errors.New("output failed")
				writer := &failingTableOutput{err: failure}
				wantErr := failure
				if shortWrite {
					writer.err = nil
					wantErr = io.ErrShortWrite
				}
				if markdown {
					writer.skipWrites = 1
				}
				r := NewStringRenderer(nil)
				r.Renderer.Markdown = markdown
				r.Renderer.IO.Out = writer
				if err := r.Renderer.RenderCodeScanningDefaultSetupConfiguration(config); !errors.Is(err, wantErr) {
					t.Errorf("output error = %v, want %v", err, wantErr)
				}
			})
		}
	}
	assertCodeScanningNilAndExporter(t, config, (*Renderer).RenderCodeScanningDefaultSetupConfiguration)
}

func assertCodeScanningSetupTable(t *testing.T, output string, markdown bool, want [][]string) {
	t.Helper()
	if markdown {
		lines := strings.Split(strings.TrimSpace(output), "\n")
		if len(lines) != len(want)+1 {
			t.Fatalf("unexpected Markdown table shape:\n%s", output)
		}
		separator := markdownTestCells(lines[1])
		if len(separator) != 2 {
			t.Fatalf("invalid Markdown separator: %q", lines[1])
		}
		for _, cell := range separator {
			if strings.Trim(cell, ":-") != "" || strings.Count(cell, "-") < 3 {
				t.Errorf("invalid Markdown separator cell: %q", cell)
			}
		}
		for i, row := range want {
			line := i
			if i > 0 {
				line++
			}
			if got := markdownTestCells(lines[line]); !reflect.DeepEqual(got, row) {
				t.Errorf("row %d = %#v, want %#v", i, got, row)
			}
		}
		return
	}
	if !strings.HasSuffix(output, "\n") {
		t.Fatalf("text table has no final newline: %q", output)
	}
	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	if len(lines) != len(want)+3 {
		t.Fatalf("unexpected text table shape:\n%s", output)
	}
	if !strings.HasPrefix(lines[0], "\u250c") ||
		!strings.HasPrefix(lines[2], "\u251c") ||
		!strings.HasPrefix(lines[len(lines)-1], "\u2514") {
		t.Fatalf("missing text table borders:\n%s", output)
	}
	for i, row := range want {
		line := 1
		if i > 0 {
			line = i + 2
		}
		cells := strings.Split(lines[line], "\u2502")
		if len(cells) != 4 || cells[0] != "" || cells[3] != "" {
			t.Fatalf("invalid text table row: %q", lines[line])
		}
		got := []string{strings.TrimSpace(cells[1]), strings.TrimSpace(cells[2])}
		if !reflect.DeepEqual(got, row) {
			t.Errorf("row %d = %#v, want %#v", i, got, row)
		}
	}
}

func TestRenderCodeScanningOptionalFields(t *testing.T) {
	for _, tt := range []struct {
		name        string
		render      func(*Renderer) error
		wantPresent []string
		wantAbsent  []string
	}{
		{
			name: "alert nested optional fields",
			render: func(r *Renderer) error {
				return r.RenderCodeScanningAlert(&github.Alert{
					Rule:               &github.Rule{},
					Tool:               &github.Tool{Name: github.Ptr("sample-tool")},
					MostRecentInstance: &github.MostRecentInstance{},
					DismissedAt:        &github.Timestamp{Time: time.Date(2099, 1, 2, 3, 4, 5, 0, time.UTC)},
				})
			},
			wantPresent: []string{"Rule:", "Severity:", "Description:", "Tool:         sample-tool\n", "Ref:", "Dismissed:", "Reason:"},
			wantAbsent:  []string{"Sec Severity:", "Location:", "Comment:", "Fixed:", "sample-tool ("},
		},
		{
			name: "database without uploader",
			render: func(r *Renderer) error {
				return r.RenderCodeQLDatabase(&github.CodeQLDatabase{})
			},
			wantAbsent: []string{"Uploader:"},
		},
		{
			name: "analysis without tool",
			render: func(r *Renderer) error {
				return r.RenderCodeScanningAnalysis(&github.ScanningAnalysis{})
			},
			wantAbsent: []string{"Tool:", "Warning:"},
		},
		{
			name: "variant analysis without optional fields",
			render: func(r *Renderer) error {
				return r.RenderCodeQLVariantAnalysis(&client.CodeQLVariantAnalysis{})
			},
			wantPresent: []string{"Scanned Repos:   0\n"},
			wantAbsent:  []string{"Controller Repo:", "Actor:", "Failure Reason:"},
		},
		{
			name: "variant repository without optional fields",
			render: func(r *Renderer) error {
				return r.RenderCodeQLVariantAnalysisRepoStatus(&client.CodeQLVariantAnalysisRepoStatus{AnalysisStatus: "pending"})
			},
			wantPresent: []string{"Status:        pending\n"},
			wantAbsent:  []string{"Repository:", "Results:", "Failure:"},
		},
		{
			name: "autofix without optional fields",
			render: func(r *Renderer) error {
				return r.RenderCodeScanningAutofix(&client.CodeScanningAutofix{Status: "pending"})
			},
			wantPresent: []string{"Status:      pending\n"},
			wantAbsent:  []string{"Description:", "Started At:"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = true
			if err := tt.render(&r.Renderer); err != nil {
				t.Fatal(err)
			}
			output := r.Stdout.String()
			for _, text := range tt.wantPresent {
				if !strings.Contains(output, text) {
					t.Errorf("missing %q in %q", text, output)
				}
			}
			for _, text := range tt.wantAbsent {
				if strings.Contains(output, text) {
					t.Errorf("unexpected %q in %q", text, output)
				}
			}
		})
	}
	t.Run("alert omitted fields", func(t *testing.T) {
		alert := &github.Alert{
			DismissedReason:  github.Ptr("not displayed"),
			DismissedComment: github.Ptr("not displayed"),
		}
		r := NewStringRenderer(nil)
		r.Renderer.Markdown = true
		if err := r.Renderer.RenderCodeScanningAlert(alert); err != nil {
			t.Fatal(err)
		}
		want := "\n\n```\n" +
			"Number:       \n" +
			"State:        \n" +
			"URL:          \n" +
			"Created:      \n" +
			"Updated:      \n" +
			"```\n\n"
		if got := r.Stdout.String(); got != want {
			t.Errorf("output = %q, want %q", got, want)
		}
	})
	t.Run("analysis empty warning", func(t *testing.T) {
		for _, warning := range []*string{nil, github.Ptr("")} {
			analysis := &github.ScanningAnalysis{
				Tool:    &github.Tool{Name: github.Ptr("sample-tool")},
				Warning: warning,
			}
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = true
			if err := r.Renderer.RenderCodeScanningAnalysis(analysis); err != nil {
				t.Fatal(err)
			}
			output := r.Stdout.String()
			if strings.Contains(output, "Warning:") || !strings.Contains(output, "Tool:          sample-tool\n") {
				t.Errorf("unexpected optional fields: %q", output)
			}
		}
	})
	t.Run("variant repository zero and empty values", func(t *testing.T) {
		r := NewStringRenderer(nil)
		r.Renderer.Markdown = true
		status := &client.CodeQLVariantAnalysisRepoStatus{
			AnalysisStatus: "complete",
			ResultCount:    github.Ptr(0),
			FailureMessage: github.Ptr(""),
		}
		if err := r.Renderer.RenderCodeQLVariantAnalysisRepoStatus(status); err != nil {
			t.Fatal(err)
		}
		want := "\n\n```\nStatus:        complete\nResults:       0\nFailure:       \n```\n\n"
		if got := r.Stdout.String(); got != want {
			t.Errorf("output = %q, want %q", got, want)
		}
	})
	t.Run("autofix empty optional values", func(t *testing.T) {
		r := NewStringRenderer(nil)
		r.Renderer.Markdown = true
		autofix := &client.CodeScanningAutofix{
			Status:      "pending",
			Description: github.Ptr(""),
			StartedAt:   github.Ptr(""),
		}
		if err := r.Renderer.RenderCodeScanningAutofix(autofix); err != nil {
			t.Fatal(err)
		}
		want := "\n\n```\nStatus:      pending\nDescription: \nStarted At:  \n```\n\n"
		if got := r.Stdout.String(); got != want {
			t.Errorf("output = %q, want %q", got, want)
		}
	})
}

func TestRenderCodeScanningDetailTextOutputError(t *testing.T) {
	failure := errors.New("output failed")
	r := NewStringRenderer(nil)
	r.Renderer.IO.Out = &failingTableOutput{err: failure}
	var err error
	logs := captureLogs(t, func() {
		err = r.Renderer.RenderSARIFID(&github.SarifID{})
	})
	if err != nil || !strings.Contains(logs, "rendering error") {
		t.Errorf("text error = %v, logs = %q", err, logs)
	}
}
