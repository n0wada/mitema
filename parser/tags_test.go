package mitema

import (
	"slices"
	"testing"
)

func TestAnnotationTags(t *testing.T) {
	src := "===\n\"\"\"\n#header\n\"\"\"\n[[X]]\n#航海 文中は\t#第三章 を参照 #航海\nA -> [\nB, # C#言語 #項目\nC\n] ## メモ\n説明 = \"#文字列\"\n#第三章を参照"
	f, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	e := f.Documents[0].Tops[0].Entries[0]
	if len(f.Annotations) != 4 || len(e.Annotations) != 2 {
		t.Fatalf("unexpected annotations: %+v", f.Annotations)
	}
	n := e.Annotations[0]
	if n.Text != "航海 文中は\t#第三章 を参照 #航海" || n.Position != (Position{6, 1}) || !slices.Equal(n.Tags, []string{"航海", "第三章", "航海"}) {
		t.Fatalf("leading annotation: %+v", n)
	}
	items := e.Relation.Terms[1].Items
	if len(items[0].Annotations) != 1 || !slices.Equal(items[0].Annotations[0].Tags, []string{"項目"}) || len(items[1].Annotations) != 0 {
		t.Fatalf("list item annotations: %+v", items)
	}
	if n := e.Annotations[1]; n.Text != "# メモ" || len(n.Tags) != 0 {
		t.Fatalf("double hash: %+v", n)
	}
	if !slices.Equal(f.Annotations[3].Tags, []string{"第三章を参照"}) {
		t.Fatalf("unattached annotation: %+v", f.Annotations[3])
	}
}
