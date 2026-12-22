package mitema

import (
	"reflect"
	"strings"
	"testing"
)

func TestLineContinuation(t *testing.T) {
	for _, nl := range []string{"\n", "\r\n"} {
		join := " \\" + nl + "\t"
		for _, pair := range [][2]string{
			{"序盤 ==> 中盤" + join + "==> いれかえ([B,C]," + join + "D) ==> 終盤", "序盤 ==> 中盤 ==> いれかえ([B,C], D) ==> 終盤"},
			{"説明 =" + join + "前半" + join + "後半", "説明 = 前半 後半"},
			{"F(A =" + join + "[説明])", "F(A = [説明])"},
		} {
			var trees [2]*File
			for i, s := range pair {
				var err error
				trees[i], err = Parse("[[物語]]" + nl + s)
				if err != nil {
					t.Fatalf("%q: %v", s, err)
				}
			}
			if !reflect.DeepEqual(trees[0].Spaces, trees[1].Spaces) || !reflect.DeepEqual(trees[0].Annotations, trees[1].Annotations) {
				t.Errorf("%q differs from %q", pair[0], pair[1])
			}
		}
		raw := "前半" + join + "後半"
		f, err := Parse("[[X]]" + nl + "説明 = \"" + raw + "\" ##注釈 \\" + nl + "次 = 独立")
		if err != nil {
			t.Fatal(err)
		}
		entries := f.Spaces[0].Realms[0].Themes[0].Entries
		if len(entries) != 2 || entries[0].Description != "\""+raw+"\"" || f.Annotations[0].Text != "注釈 \\" || entries[1].Position.Line != 4 {
			t.Errorf("quoted text, comment or position changed: %+v", f)
		}
	}
}

func TestInvalidLineContinuation(t *testing.T) {
	for _, s := range []string{"A \\", "A \\\n", "A \\ \n ==> B", "A \\ ##注釈\n ==> B", "A\t\\\n ==> B", "A -> B \\\n?", "@ \\\n x(y)\nA"} {
		if _, err := Parse("[[X]]\n" + s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	_, err := Parse("[[X]]\n序盤 \\\n  ==> 中盤 \\")
	if err == nil || !strings.HasPrefix(err.Error(), "3:10:") {
		t.Errorf("unexpected error position: %v", err)
	}
}
