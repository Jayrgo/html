package html

import (
	"io"
)

// Element represents an HTML element with its name, attributes, child
// nodes, and a void marker suppressing the closing tag during rendering.
type Element struct {
	Name  string
	Void  bool
	Attrs AttrMap
	Nodes Nodes
}

// Render writes the HTML element to the provided writer
// It uses a template to render the element with its attributes and child nodes
// Returns an error if the rendering fails
func (e Element) Render(wr io.Writer) error {
	if len(e.Name) == 0 {
		return nil
	}

	return tpl.ExecuteTemplate(wr, "element", e)
}
