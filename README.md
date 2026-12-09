# go-gh-extension

Go library for the GitHub CLI extension

## Table output

Tables created by a `Renderer` use a text table by default. Set
`RendererOptions.Format` to `render.FormatMarkdown` or
`render.FormatMarkdownShort` (`md`) to switch every table
rendered by that renderer, including the built-in `Render*` functions, to
tablewriter's standard Markdown renderer. `NewRenderer` resolves the format
into `Renderer.Markdown`, which can also be set directly, for example on a
`StringRenderer`. Other `Format` values keep the text table:

```go
r := render.NewRenderer(render.RendererOptions{Format: render.FormatMarkdown})
table := r.NewTableWriter([]string{"Name", "Detail"})
table.Append([]string{"example", "First line\nSecond line"})
if err := table.Render(); err != nil {
    return err
}
```

Import `github.com/srz-zumix/go-gh-extension/pkg/render` for this example.
`RendererOptions.Exporter` selects structured output, such as JSON, instead.
The `Renderer.Markdown` setting is read when a table is created. Markdown
headers and rows escape HTML, backslashes, and pipes, and convert line endings
to `<br>`. Caller-owned slices are not modified. Header case and empty columns
are preserved, and automatic wrapping is disabled.

`Configure` remains available for explicit formatting overrides. Re-enabling
wrapping, truncation, or autoformatting can invalidate Markdown cell escaping.
`Render` returns output errors, including short writes, even when native
table renderers ignore them. The first such error is retained for the
lifetime of the table; create a new table to retry after an output failure.
`Append` continues to log and discard underlying append errors.

`RenderCodeQualitySetup`, `RenderCodeScanningDefaultSetupConfiguration`, and
`RenderRepositorySecurityFeatureStatus` render their detail fields as a
`FIELD`/`VALUE` table in both text and Markdown formats. `RenderDependabotAlert`,
`RenderSecretScanningAlert`, `RenderCodeSecurityConfiguration`,
`RenderDefaultCodeSecurityConfiguration`,
`RenderRepositoryCodeSecurityConfiguration`, the other Code Scanning detail
renderers, `RenderRuleSuiteDetail`, `RenderSBOMPackagesVersionList`,
`RenderSBOMReportGeneration`, and `RenderDependencyGraphSnapshotResult` use
fenced code blocks when Markdown is enabled. `RenderDiff` uses a `diff` code
block without adding ANSI color codes.
Workflow dependency trees, DOT, draw.io, and Mermaid output, as well as generic
DOT, draw.io, and Mermaid graphs, also use fenced code blocks; Mermaid blocks
render as diagrams. Deployment environment details, push rule bypass request
details, and team trees also use fenced code blocks. `RenderUserMappingsYAML`
wraps YAML in a `yaml` code block in Markdown mode. `RenderPermission` uses
a single-column Markdown table and keeps its plain scalar text output.
Name renderers output Markdown bullet lists.

## Output format flags

`cmdflags.AddRendererFormatFlags` registers `--format {json|markdown|md}`, `--jq`,
and `--template`, and stores the selection in `render.RendererOptions`:

```go
var renderOptions render.RendererOptions
cmd := &cobra.Command{
    RunE: func(cmd *cobra.Command, args []string) error {
        r := render.NewRenderer(renderOptions)
        return r.RenderUserWithRole(users)
    },
}
cmdflags.AddRendererFormatFlags(cmd, &renderOptions)
```

Without `--format`, output is a text table. `--format json` sets `Exporter`;
`--format markdown` and `--format md` set `Format` to `render.FormatMarkdown`
and `render.FormatMarkdownShort`, respectively. `--jq` and `--template` are
accepted only with `--format json`. The options are populated in `PreRunE`, so
create the renderer in `RunE`.
