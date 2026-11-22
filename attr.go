package html

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// AttrMap holds HTML attributes keyed by their name. Values render as
// follows: nil values skip the attribute entirely, true booleans emit a
// bare attribute name (e.g. required), and all other values are formatted
// and emitted as name='value'.
type AttrMap map[string]any

// Add appends values to the named attribute, space-separated, creating
// the attribute if it does not exist yet. Empty values are skipped, so
// Add never produces leading/trailing or duplicate separators.
func (m AttrMap) Add(key string, values ...string) {
	m.AddJoin(key, " ", values...)
}

// AddJoin appends values to the named attribute joined by a custom
// separator (e.g. ";" for the style attribute), creating the attribute
// if it does not exist yet. Empty values are skipped.
func (m AttrMap) AddJoin(key, sep string, values ...string) {
	nonEmpty := make([]string, 0, len(values))
	for _, v := range values {
		if v != "" {
			nonEmpty = append(nonEmpty, v)
		}
	}
	if len(nonEmpty) == 0 {
		return
	}

	existing, _ := m[key].(string)
	if existing != "" {
		existing += sep
	}
	m[key] = existing + strings.Join(nonEmpty, sep)
}

// String renders the attribute map as a space-separated list of
// name='value' pairs suitable for direct embedding into an opening tag.
// Attributes render in sorted key order, so identical maps always
// produce identical output.
func (m AttrMap) String() string {
	builder := strings.Builder{}

	insertSep := false
	concat := func(k string, value string) {
		if insertSep {
			builder.WriteString(" ")
		}
		builder.WriteString(k)
		builder.WriteString("='")
		builder.WriteString(value)
		builder.WriteString("'")
		insertSep = true
	}

	for _, k := range slices.Sorted(maps.Keys(m)) {
		switch v := m[k].(type) {
		case nil:
			continue
		case bool:
			if v {
				if insertSep {
					builder.WriteString(" ")
				}
				builder.WriteString(k)
				insertSep = true
			}
		case string:
			concat(k, v)
		case int:
			concat(k, strconv.Itoa(v))
		case int64:
			concat(k, strconv.FormatInt(v, 10))
		default:
			concat(k, fmt.Sprint(v))
		}
	}

	return builder.String()
}
