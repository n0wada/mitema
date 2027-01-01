package mitema

import (
	"encoding/json"
	"os"
	"strings"
)

type descriptionKey struct {
	world, realm, theme, path, term, scopeOfApplication string
	block                                               Position // Each define body has its own descriptions.
}

func isDescription(e Entry) bool {
	return e.Kind == "definition" && len(e.SynonymPaths) == 0
}

// Use structural identity, including path boundaries and argument order.
// Emphasis and annotations describe an occurrence, not the term.
func termKey(t Term) string {
	var b tableBuilder
	e := b.term(t)
	clearPresentation(&e)
	data, err := json.Marshal(e)
	if err != nil {
		panic(err) // Elements from the parser are acyclic and contain only data.
	}
	return string(data)
}

func clearPresentation(e *Element) {
	e.Emphasis, e.Annotations = 0, Annotations{}
	for i := range e.Elements {
		clearPresentation(&e.Elements[i])
	}
	for _, op := range e.Operators {
		if label, ok := op.Label.(*Element); ok {
			clearPresentation(label)
		}
	}
}

type lineSpan struct{ first, last int }

func withoutLines(src string, spans, paragraphs []lineSpan) string {
	lines := strings.SplitAfter(src, "\n")
	for _, span := range spans {
		clear(lines[span.first-1 : span.last])
	}
	// When replaced definitions were the only separator between paragraphs,
	// keep a blank line so reparsing cannot merge two prose paragraphs.
	for i := 1; i < len(paragraphs); i++ {
		before, after := paragraphs[i-1].last, paragraphs[i].first-1
		for before < after && lines[before] == "" {
			before++
		}
		if before == after {
			newline := "\n"
			if strings.HasSuffix(lines[paragraphs[i-1].last-1], "\r\n") {
				newline = "\r\n"
			}
			lines[after] = newline + lines[after]
		}
	}
	return strings.Join(lines, "")
}

// Add parses a fragment in the current scope. On error the file is unchanged.
// As with Parse, treat the returned syntax tree as read-only between edits.
func (f *File) Add(fragment string) error {
	if fragment == "" {
		return nil
	}
	src := f.source
	if src != "" && !strings.HasSuffix(src, "\n") {
		if strings.Contains(src, "\r\n") {
			src += "\r"
		}
		src += "\n"
	}
	next, err := Parse(src + fragment)
	if err != nil {
		return err
	}
	*f = *next
	return nil
}

// Save writes the normalized source from Parse and Add, preserving other text.
func (f *File) Save(path string) error {
	return os.WriteFile(path, []byte(f.source), 0666)
}

// The same file can occur more than once in the input.
type descriptionRef struct {
	fileIndex int
	entry     *Entry
}

// Compute each structural key once. Emission only needs to skip earlier occurrences.
func supersededDescriptions(files []*File) map[descriptionRef]bool {
	if len(files) < 2 {
		return nil
	}
	last := make(map[descriptionKey]descriptionRef)
	superseded := make(map[descriptionRef]bool)
	for i, f := range files {
		f.walkHeadings(func(h heading) error {
			for j, e := range h.entries {
				if !isDescription(e) {
					continue
				}
				key := h.descriptionKey(e)
				if prev, ok := last[key]; ok {
					superseded[prev] = true
				}
				last[key] = descriptionRef{i, &h.entries[j]}
			}
			return nil
		})
	}
	return superseded
}

func (h heading) descriptionKey(e Entry) descriptionKey {
	return descriptionKey{
		world: h.key.world, realm: h.key.realm, theme: h.key.theme, path: h.key.path,
		term: termKey(e.Left), scopeOfApplication: e.ScopeOfApplication,
	}
}
