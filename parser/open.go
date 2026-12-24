package mitema

// Open records a reference without loading or copying the target realm.
type Open struct {
	World string `json:"world"`
	Realm string `json:"realm"`
	Alias string `json:"alias"`
}

func (p *parser) openRealm() (Open, error) {
	var o Open
	if err := p.next(); err != nil {
		return o, err
	}
	var err error
	if o.World, err = p.name(); err != nil {
		return o, err
	}
	if err = p.expect("."); err != nil {
		return o, err
	}
	if p.tok.syntax() == "as" {
		return o, p.errorf("open のレルム名が必要です")
	}
	if o.Realm, err = p.readName(true); err != nil {
		return o, err
	}
	o.Alias = o.Realm
	if p.tok.syntax() == "as" {
		if err = p.next(); err != nil {
			return o, err
		}
		if o.Alias, err = p.name(); err != nil {
			return o, err
		}
	}
	if _, exists := p.opens[o.Alias]; exists {
		return o, p.errorf("open の別名 %q が重複しています", o.Alias)
	}
	if err = p.lineEnd(); err != nil {
		return o, err
	}
	if p.opens == nil {
		p.opens = make(map[string]Open)
	}
	p.opens[o.Alias] = o
	return o, nil
}

// A qualified call targets the opened realm even when no declaration
// is loaded there. Never fall back to the caller's own namespace.
func (k schemaKey) target(n Name) schemaKey {
	if n.World != "" {
		k.world = n.World
	}
	if n.Realm != "" {
		k.realm = n.Realm
	}
	k.name = n.Parts[0]
	return k
}
