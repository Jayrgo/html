package html

import "io"

// Node is any renderable value in a document tree: an Element, a Nodes
// slice, or any other value that is emitted as escaped text.
type Node any

// Nodes is an ordered slice of HTML nodes forming the children of an
// element or the content of a document region.
type Nodes []Node

// Render writes all nodes of the slice to wr in order. Nested Nodes
// slices are rendered recursively, Elements through the element template,
// and any other value as escaped text. It returns the first rendering
// error encountered, if any.
func (n Nodes) Render(wr io.Writer) error {
	for _, n := range n {
		switch v := n.(type) {
		case Nodes:
			err := v.Render(wr)
			if err != nil {
				return err
			}
		case Element:
			err := v.Render(wr)
			if err != nil {
				return err
			}
		default:
			err := tpl.ExecuteTemplate(wr, "node", v)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
