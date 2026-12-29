package mitema

import "strings"

// Cell retains the trimmed source even when interpreted as a relation.
type Cell struct {
	Raw, Text string
	Resource  string
	Relation  *Relation
	Emphasis  Emphasis
}

// Inspect one physical line before ordinary tokenization. A negative offset
// marks an ambiguous separator, diagnosed only at statement boundaries.
func splitPair(src string) (string, int, bool) {
	line, _, _ := strings.Cut(src, "\n")
	line = strings.TrimSuffix(line, "\r")
	line = strings.TrimLeft(line, " \t")
	if !strings.Contains(line, "||") || strings.HasPrefix(line, "#") ||
		strings.HasPrefix(line, docDelimiter) {
		return "", 0, false
	}
	for _, marker := range []string{worldMarker, realmMarker} {
		if strings.HasPrefix(line, marker+" ") || strings.HasPrefix(line, marker+"\t") {
			return "", 0, false
		}
	}
	at := -1
	quoted := false
	for i := 0; i < len(line); i++ {
		if line[i] == '"' {
			quoted = !quoted
		}
		if quoted {
			continue
		}
		if strings.HasPrefix(line[i:], "##") || line[i] == '^' {
			return line[:i], at, at >= 0
		}
		if strings.HasPrefix(line[i:], "||") {
			if at >= 0 {
				return line, -1, true
			}
			at = i
		}
	}
	return line, at, at >= 0
}

func (p *parser) cell(raw string) Cell {
	raw = strings.Trim(raw, " \t")
	c := Cell{Raw: raw, Text: raw}
	q := parser{src: raw, line: 1, col: 1, opens: p.opens, parameters: p.parameters}
	if q.scan() != nil {
		return c
	}
	if q.tok.kind == "quoted" && q.off == len(raw) {
		c.Text = q.tok.text
		return c
	}
	if q.tok.syntax() == "<" {
		look := q
		if a, err := look.resource(); err == nil && look.tok.kind == "eof" {
			c.Resource = a.Resource
			return c
		}
	}
	if e, err := q.entry(); err == nil && e.Kind == "relation" && q.tok.kind == "eof" {
		c.Relation, c.Emphasis = e.Relation, e.Emphasis
	}
	return c
}

func (p *parser) juxtaposition() (Entry, error) {
	line, i, _ := splitPair(p.tok.text)
	e := Entry{Kind: "juxtaposition", Position: p.tok.pos}
	if i < 0 {
		return e, p.errorf("併記の区切り || は一行に一つだけです")
	}
	e.Pair = &[2]Cell{p.cell(line[:i]), p.cell(line[i+2:])}
	if e.Pair[0].Raw == "" && e.Pair[1].Raw == "" {
		return e, p.errorf("併記には少なくとも片側に内容が必要です")
	}
	return e, p.next()
}
