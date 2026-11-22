// Package html provides a minimal, dependency-free HTML construction
// toolkit: elements are built as typed Go values (Element), collected in
// Nodes slices, and rendered through a small internal template into any
// io.Writer. Attributes escape automatically; untrusted text passed as a
// node is escaped by html/template, while trusted raw markup can be
// injected via the template.HTML aliases (HTML, CSS, JS, ...).
package html
