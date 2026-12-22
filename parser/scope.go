package mitema

import (
	"fmt"
	"slices"
)

type headingKey struct{ space, realm, theme, path string }

type heading struct {
	key         headingKey
	path        []string
	pos         Position
	meta        []Metadata
	annotations []Annotation
	docs        []DocComment
	entries     []Entry
}

func (h heading) hasInfo() bool {
	return len(h.meta) > 0 || len(h.annotations) > 0 || len(h.docs) > 0
}

func (f *File) walkHeadings(visit func(heading) error) error {
	for _, space := range f.Spaces {
		for _, realm := range space.Realms {
			for _, t := range realm.Themes {
				key := headingKey{space: space.Name, realm: realm.Name, theme: t.Name}
				if err := visit(heading{key, nil, t.Position, t.Metadata, t.Annotations, t.DocComments, t.Entries}); err != nil {
					return err
				}
				for _, s := range t.Sections {
					// Quote components separately so literal dots never split a name.
					key.path = fmt.Sprintf("%q", s.Path.Parts)
					if err := visit(heading{key, s.Path.Parts, s.Position, s.Metadata, s.Annotations, s.DocComments, s.Entries}); err != nil {
						return err
					}
				}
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
				return fmt.Errorf("%s: 同じ見出しのメタデータ、タグ、注釈、Doc コメントは一か所にまとめてください（先の見出し %s）", where(i, h.pos), where(prev.file, prev.pos))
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

// Scope identifies a theme or an exact section path within a space and realm.
// Empty Space and Realm select their unnamed counterparts. An empty Section selects
// statements directly under the theme.
type Scope struct {
	Space   string
	Realm   string
	Theme   string
	Section Name
}

// Entries returns pointers into the original trees in file and source order.
// Later descriptions replace earlier ones. Relations and synonyms retain duplicates.
func (s Scope) Entries(files ...*File) []*Entry {
	var result []*Entry
	last := make(map[string]int)
	add := func(entries []Entry) {
		for i := range entries {
			if len(files) > 1 && isDescription(entries[i]) {
				k := termKey(entries[i].Left)
				if prev, ok := last[k]; ok {
					result[prev] = nil
				}
				last[k] = len(result)
			}
			result = append(result, &entries[i])
		}
	}
	for _, file := range files {
		for _, space := range file.Spaces {
			if space.Name != s.Space {
				continue
			}
			for _, realm := range space.Realms {
				if realm.Name != s.Realm {
					continue
				}
				for _, theme := range realm.Themes {
					if theme.Name != s.Theme {
						continue
					}
					if len(s.Section.Parts) == 0 {
						add(theme.Entries)
						continue
					}
					for _, section := range theme.Sections {
						if slices.Equal(section.Path.Parts, s.Section.Parts) {
							add(section.Entries)
						}
					}
				}
			}
		}
	}
	return slices.DeleteFunc(result, func(e *Entry) bool { return e == nil })
}
