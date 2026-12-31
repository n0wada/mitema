package mitema_test

import (
	"slices"
	"testing"

	"mitema"
)

func TestScopeEntries(t *testing.T) {
	first, err := mitema.Parse(`[[T]]
    A = implicit
=== R
[[T]]
    A = direct
[B.C]
    A = first
[B.C]
    A = second
["B.C"]
    A = literal
[[T]]
    A = reopened
=== S
[[T]]
[B.C]
    A = other
=== R
[[T]]
[B.C]
    A = third`)
	if err != nil {
		t.Fatal(err)
	}
	second, err := mitema.Parse("===\n[[T]]\n    A = explicit\n=== R\n[[T]]\n[B.C]\n    A = third\n[[U]]\n[B.C]\n    A = unrelated")
	if err != nil {
		t.Fatal(err)
	}
	scope := mitema.Scope{Theme: "T"}
	unnamed := scope.Entries(first, second)
	var realm *mitema.Realm = &first.Worlds[0].Realms[0]
	var theme *mitema.Theme = &realm.Themes[0]
	if scope.Entries(first)[0] != &theme.Entries[0] || len(unnamed) != 1 || unnamed[0] != &second.Worlds[0].Realms[0].Themes[0].Entries[0] {
		t.Fatal("lookup did not preserve the original entries")
	}
	check := func(realm string, path []string, want ...string) {
		t.Helper()
		scope := mitema.Scope{Realm: realm, Theme: "T", Section: mitema.Name{Parts: path}}
		var got []string
		for _, entry := range scope.Entries(first, second) {
			got = append(got, entry.Description)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%+v: got %v, want %v", scope, got, want)
		}
	}
	check("", nil, "explicit")
	check("R", nil, "reopened")
	check("R", []string{"B", "C"}, "third")
	check("R", []string{"B.C"}, "literal")
	check("R", []string{"B"})
	check("S", []string{"B", "C"}, "other")
}
