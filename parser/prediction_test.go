package mitema_test

import (
	"encoding/json"
	"testing"

	"mitema"
)

func TestPrediction(t *testing.T) {
	f, err := mitema.Parse(`[[T]]
    ?位置 -> ?速度 -> 時刻?
    A -> [?*B*, ?C + D, ?(E -> F), ??]
    F(?A, ?G(), B?)
`)
	if err != nil {
		t.Fatal(err)
	}
	entries := f.Worlds[0].Realms[0].Themes[0].Entries
	terms := entries[0].Relation.Terms
	if terms[0].Items[0].Uncertainty != mitema.Prediction || terms[1].Items[0].Uncertainty != mitema.Prediction || terms[2].Items[0].Uncertainty != mitema.Uncertain {
		t.Fatal(terms)
	}
	items := entries[1].Relation.Terms[1].Items
	for _, i := range items[:3] {
		if i.Uncertainty != mitema.Prediction {
			t.Fatal(i)
		}
	}
	if !items[3].Unknown || items[3].Uncertainty != mitema.NoUncertainty {
		t.Fatal(items[3])
	}
	tables := f.Tables()
	rows := tables.Statements
	args := rows[len(rows)-1].Elements
	if args[0].Uncertainty != mitema.Prediction || args[1].Uncertainty != mitema.Prediction || args[2].Uncertainty != mitema.Uncertain {
		t.Fatal(args)
	}
	data, err := json.Marshal(tables)
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Statements []struct{ Elements []struct{ Uncertainty string } }
	}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Statements) == 0 || out.Statements[0].Elements[0].Uncertainty != "prediction" {
		t.Fatalf("missing prediction: %+v", out)
	}
}

func TestInvalidPrediction(t *testing.T) {
	for _, s := range []string{"?位置? -> B", "A -> ? B", "A -> ?[B, C]", "A -> ?*??*", "A -> ???", "F(?A?)", "?A = B", "define F(?A)", "A -> B + ?C", "?A ~> B"} {
		if _, err := mitema.Parse("[[T]]\n    " + s); err == nil {
			t.Errorf("accepted %s", s)
		}
	}
}
