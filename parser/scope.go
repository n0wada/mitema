package mitema

import (
	"fmt"
	"slices"
)

type headingKey struct{ world, realm, theme, path string }

type heading struct {
	key         headingKey
	path        []string
	pos         Position
	meta        []Metadata
	annotations []Annotation
	entries     []Entry
	comments    []Paragraph
}

func (h heading) hasInfo() bool {
	return len(h.meta) > 0 || len(h.annotations) > 0
}

func (f *File) walkHeadings(visit func(heading) error) error {
	for _, world := range f.Worlds {
		for _, realm := range world.Realms {
			if err := realm.walkHeadings(world.Name, visit); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Realm) walkHeadings(world string, visit func(heading) error) error {
	for _, t := range r.Themes {
		key := headingKey{world: world, realm: r.Name, theme: t.Name}
		if err := visit(heading{key, nil, t.Position, t.Metadata, t.Annotations, t.Entries, t.Comments}); err != nil {
			return err
		}
		for _, s := range t.Sections {
			// Quote components separately so literal dots never split a name.
			key.path = fmt.Sprintf("%q", s.Path.Parts)
			if err := visit(heading{key, s.Path.Parts, s.Position, s.Metadata, s.Annotations, s.Entries, s.Comments}); err != nil {
				return err
			}
		}
	}
	return nil
}

// ValidateHeadings checks section 7.5 across files in argument order.
func ValidateHeadings(files ...*File) error {
	type location struct {
		file int
		pos  Position
	}
	seen := make(map[headingKey]location)
	for i, f := range files {
		err := f.walkHeadings(func(h heading) error {
			if !h.hasInfo() {
				return nil
			}
			if prev, ok := seen[h.key]; ok {
				where := func(file int, p Position) string {
					s := fmt.Sprintf("%d:%d", p.Line, p.Column)
					if len(files) > 1 {
						return fmt.Sprintf("ファイル%d %s", file+1, s)
					}
					return s
				}
				return fmt.Errorf("%s: 同じ見出しのメタデータ、タグ、注釈は一か所にまとめてください（先の見出し %s）", where(i, h.pos), where(prev.file, prev.pos))
			}
			seen[h.key] = location{i, h.pos}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

type schemaKey struct{ world, realm, name string }

type declarationRef struct {
	fileIndex int
	entry     *Entry
	theme     string
	section   []string
}

type declarations map[schemaKey][]declarationRef

// Resolve declarations before visiting bodies. An overwritten body must not
// contribute statements or register names used only inside it.
func lastDeclarations(files []*File) declarations {
	last := make(declarations)
	for index, f := range files {
		f.walkHeadings(func(h heading) error {
			for i := range h.entries {
				e := &h.entries[i]
				if e.Kind == "define" {
					key := schemaKey{h.key.world, h.key.realm, e.Signature.Name.Parts[0]}
					refs := last[key]
					ref := declarationRef{fileIndex: index, entry: e, theme: h.key.theme, section: h.path}
					j := slices.IndexFunc(refs, func(old declarationRef) bool { return sameSignature(old.entry.Signature, e.Signature) })
					if j < 0 {
						last[key] = append(refs, ref)
					} else {
						refs[j] = ref
					}
				}
			}
			return nil
		})
	}
	return last
}

func (d declarations) superseded(world, realm string, index int, e *Entry) bool {
	if e.Kind != "define" {
		return false
	}
	key := schemaKey{world, realm, e.Signature.Name.Parts[0]}
	return !slices.ContainsFunc(d[key], func(ref declarationRef) bool { return ref.fileIndex == index && ref.entry == e })
}

// Scope identifies a theme or an exact section path within a world and realm.
// Empty World and Realm select their unnamed counterparts. An empty Section selects
// statements directly under the theme.
type Scope struct {
	World   string
	Realm   string
	Theme   string
	Section Name
}

// Entries returns pointers into the original trees in file and source order.
// Only the last declaration per signature in the realm and last description in the scope
// are visible. Relations and synonyms retain duplicates.
func (s Scope) Entries(files ...*File) []*Entry {
	var result []*Entry
	last := make(map[[2]string]int)
	decls := lastDeclarations(files)
	add := func(index int, entries []Entry) {
		for i := range entries {
			if decls.superseded(s.World, s.Realm, index, &entries[i]) {
				continue
			}
			if len(files) > 1 && isDescription(entries[i]) {
				k := [2]string{termKey(entries[i].Left), entries[i].ScopeOfApplication}
				if prev, ok := last[k]; ok {
					result[prev] = nil
				}
				last[k] = len(result)
			}
			result = append(result, &entries[i])
		}
	}
	for index, file := range files {
		for _, world := range file.Worlds {
			if world.Name != s.World {
				continue
			}
			for _, realm := range world.Realms {
				if realm.Name != s.Realm {
					continue
				}
				for _, theme := range realm.Themes {
					if theme.Name != s.Theme {
						continue
					}
					if len(s.Section.Parts) == 0 {
						add(index, theme.Entries)
						continue
					}
					for _, section := range theme.Sections {
						if slices.Equal(section.Path.Parts, s.Section.Parts) {
							add(index, section.Entries)
						}
					}
				}
			}
		}
	}
	return slices.DeleteFunc(result, func(e *Entry) bool { return e == nil })
}
