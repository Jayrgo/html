# html

A minimal, dependency-free HTML construction toolkit. Elements are
built as typed Go values (`Element`), collected in `Nodes` slices, and
rendered through a small internal template into any `io.Writer`.
Attributes escape automatically; untrusted text passed as a node is
escaped by `html/template`, while trusted raw markup can be injected
via the `template.HTML` aliases (`HTML`, `CSS`, `JS`, ...).

Void elements carry a `Void` marker that suppresses the closing tag.
Rendering recycles byte buffers through a `sync.Pool`, so building a
subtree fragment and writing it into a parent costs no extra
allocations beyond the pooled buffers.

## Usage

```go
card := html.Element{
    Name:  "div",
    Attrs: html.AttrMap{
        "class": "card",
    },
    Nodes: html.Nodes{
        html.Element{
            Name:  "p",
            Nodes: html.Nodes{"Hello, ", html.NBSP, "world"},
        },
    },
}
err := html.Render(card, os.Stdout)
```

Untrusted text stays as plain `string` nodes and is escaped on render;
trusted markup is wrapped in the aliases, e.g. `html.HTML("<b>bold</b>")`.

## License

MIT — see [LICENSE](LICENSE).
