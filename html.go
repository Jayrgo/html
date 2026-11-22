package html

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"strings"
	"sync"
)

// The type aliases expose html/template's content types for trusted,
// pre-escaped markup: values of these types bypass contextual escaping
// during rendering, unlike plain strings.
type (
	CSS      = template.CSS
	HTML     = template.HTML
	HTMLAttr = template.HTMLAttr
	JS       = template.JS
	JSStr    = template.JSStr
	URL      = template.URL
	Srcset   = template.Srcset
)

// NBSP is a non-breaking space as pre-escaped HTML.
const (
	NBSP = HTML("&nbsp;")
)

// tpl hosts the internal element/nodes rendering templates; see init.
var tpl = template.New("")

// bufferPool recycles byte buffers for rendering subtree fragments.
var bufferPool = sync.Pool{
	New: func() any {
		return bytes.NewBuffer([]byte{})
	},
}

// getBuffer fetches a buffer from the pool.
func getBuffer() *bytes.Buffer {
	return bufferPool.Get().(*bytes.Buffer)
}

// init parses the two rendering templates: "node" emits any value via
// html/template escaping, "element" renders an Element with its
// attributes, child nodes, and conditional closing tag.
func init() {
	template.Must(
		tpl.Funcs(template.FuncMap{
			"html": func(s string) template.HTML {
				return template.HTML(s)
			},
			"join": func(sep string, elems ...any) string {
				builder := strings.Builder{}

				insertSep := false
				write := func(s string) {
					if len(s) == 0 {
						return
					}

					if insertSep {
						builder.WriteString(sep)
					}
					builder.WriteString(s)
					insertSep = true
				}

				for _, e := range elems {
					switch v := e.(type) {
					case nil:
						continue
					case string:
						write(v)
					default:
						write(fmt.Sprint(v))
					}
				}

				return builder.String()
			},
			"node": func(node any) (any, error) {
				switch v := node.(type) {
				case nil:
					return "", nil
				case Nodes:
					buf := getBuffer()
					defer bufferPool.Put(buf)
					defer buf.Reset()

					err := v.Render(buf)
					if err != nil {
						return "", err
					}

					return HTML(buf.String()), nil
				case Element:
					buf := bufferPool.Get().(*bytes.Buffer)
					defer bufferPool.Put(buf)
					defer buf.Reset()

					err := v.Render(buf)
					if err != nil {
						return "", err
					}

					return HTML(buf.String()), nil
				}

				return node, nil
			},
		}).Parse(`{{- define "node" -}}{{.}}{{- end -}}
			{{- define "element" -}}
			{{- html (join "" (join " " (join  "" "<" .Name) .Attrs) ">") -}}
			{{- range $node := .Nodes -}}
			{{- node $node -}}
			{{- end -}}
			{{- if not .Void -}}
			{{- html (join "" "</" .Name ">") -}}
			{{- end -}}
			{{- end -}}`,
		),
	)
}

// Render writes the given node tree to wr. It dispatches on the concrete
// node type — Nodes slices render recursively, Elements through the
// element template — and anything else is emitted escaped as text.
func Render(n Node, wr io.Writer) error {
	switch v := n.(type) {
	case Nodes:
		return v.Render(wr)
	case Element:
		return v.Render(wr)
	case []Node:
		for _, n := range v {
			err := Render(n, wr)
			if err != nil {
				return err
			}
		}
		return nil
	default:
		return tpl.ExecuteTemplate(wr, "node", v)
	}
}
