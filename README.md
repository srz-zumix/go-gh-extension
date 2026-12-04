# go-gh-extension

Go library for the GitHub CLI extension

## Table output

Tables created by a `Renderer` use a text table by default. Set
`Renderer.Markdown` to switch every table rendered by that renderer, including
the built-in `Render*` functions, to tablewriter's standard Markdown renderer:

```go
r := render.NewRenderer(nil)
r.Markdown = true
table := r.NewTableWriter([]string{"Name", "Detail"})
table.Append([]string{"example", "First line\nSecond line"})
if err := table.Render(); err != nil {
    return err
}
```

Import `github.com/srz-zumix/go-gh-extension/pkg/render` for this example.
The setting is read when a table is created. Markdown headers and rows escape
HTML, backslashes, and pipes, and convert line endings to `<br>`. Caller-owned
slices are not modified. Header case and empty columns are preserved, and
automatic wrapping is disabled.

`Configure` remains available for explicit formatting overrides. Re-enabling
wrapping, truncation, or autoformatting can invalidate Markdown cell escaping.
`Render` returns output errors, including short writes, even when the native
Markdown renderer ignores them. The first such error is retained for the
lifetime of the table; create a new table to retry after an output failure.
`Append` continues to log and discard underlying append errors.
