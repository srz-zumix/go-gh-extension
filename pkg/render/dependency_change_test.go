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
)

func TestRenderDependencyGraphSnapshotResult(t *testing.T) {
	result := &github.DependencyGraphSnapshotCreationData{
		ID:        17,
		CreatedAt: &github.Timestamp{Time: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)},
		Result:    github.Ptr("SUCCESS"),
		Message:   github.Ptr("example ``` message"),
	}
	wantText := "ID:         17\nCreatedAt:  2026-01-02 03:04:05\n" +
		"Result:     SUCCESS\nMessage:    example ``` message\n"

	text := NewStringRenderer(nil)
	if err := text.Renderer.RenderDependencyGraphSnapshotResult(result); err != nil {
		t.Fatal(err)
	}
	if got := text.Stdout.String(); got != wantText {
		t.Errorf("text output = %q, want %q", got, wantText)
	}

	markdown := NewStringRenderer(nil)
	markdown.Renderer.Markdown = true
	var renderErr error
	logs := captureLogs(t, func() {
		renderErr = markdown.Renderer.RenderDependencyGraphSnapshotResult(result)
	})
	if renderErr != nil || strings.Contains(logs, "markdown output is not supported") {
		t.Fatalf("Markdown error = %v, logs = %q", renderErr, logs)
	}
	if got, want := markdown.Stdout.String(), "\n\n````\n"+wantText+"````\n\n"; got != want {
		t.Errorf("Markdown output = %q, want %q", got, want)
	}

	exported := NewStringRenderer(cmdutil.NewJSONExporter())
	exported.Renderer.Markdown = true
	if err := exported.Renderer.RenderDependencyGraphSnapshotResult(result); err != nil {
		t.Fatal(err)
	}
	expectedJSON, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var got, want any
	if err := json.Unmarshal(exported.Stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(expectedJSON, &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("JSON output = %#v, want %#v", got, want)
	}
}

func TestRenderDependencyGraphSnapshotResultEmptyAndWriteError(t *testing.T) {
	r := NewStringRenderer(nil)
	r.Renderer.Markdown = true
	if err := r.Renderer.RenderDependencyGraphSnapshotResult(nil); err != nil || r.Stdout.Len() != 0 {
		t.Fatalf("nil result: error = %v, output = %q", err, r.Stdout.String())
	}
	if err := r.Renderer.RenderDependencyGraphSnapshotResult(&github.DependencyGraphSnapshotCreationData{}); err != nil {
		t.Fatal(err)
	}
	want := "\n\n```\nID:         0\nCreatedAt:  \nResult:     \nMessage:    \n```\n\n"
	if got := r.Stdout.String(); got != want {
		t.Errorf("empty fields output = %q, want %q", got, want)
	}

	failure := errors.New("output failed")
	for _, tt := range []struct {
		name   string
		writer *failingTableOutput
		want   error
	}{
		{"write error", &failingTableOutput{err: failure}, failure},
		{"short write", &failingTableOutput{}, io.ErrShortWrite},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := NewStringRenderer(nil)
			r.Renderer.Markdown = true
			r.Renderer.IO.Out = tt.writer
			if err := r.Renderer.RenderDependencyGraphSnapshotResult(&github.DependencyGraphSnapshotCreationData{}); !errors.Is(err, tt.want) {
				t.Errorf("write error = %v, want %v", err, tt.want)
			}
		})
	}
}
