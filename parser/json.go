package mitema

import "encoding/json"

// MarshalJSON encodes the interchange format in SPEC section 10. Keep this
// projection local to Tables: description keys also marshal Element directly.
func (t Tables) MarshalJSON() ([]byte, error) {
	out := struct {
		Declarations []jsonDeclaration `json:"declarations"`
		Statements   []jsonStatement   `json:"statements"`
	}{
		Declarations: make([]jsonDeclaration, len(t.Declarations)),
		Statements:   make([]jsonStatement, len(t.Statements)),
	}
	for i, s := range t.Declarations {
		out.Declarations[i] = jsonDeclaration{
			Opens: s.Opens, ID: s.ID, World: s.World, Realm: s.Realm, Theme: s.Theme,
			Section: jsonStrings(s.Section),
			Kind:    s.Kind, Name: s.Name, Elements: jsonElements(s.Elements),
			Metadata: jsonMetadataList(s.Metadata), Tags: jsonStrings(s.Tags),
			Notes: jsonStrings(s.Notes), Like: s.Like, Doc: jsonStrings(s.Doc),
		}
	}
	for i, s := range t.Statements {
		out.Statements[i] = jsonStatement{
			View: s.View, ID: s.ID, SchemaID: s.SchemaID, OwnerID: s.OwnerID,
			Elements: jsonElements(s.Elements), Emphasis: s.Emphasis,
			Metadata: jsonMetadataList(s.Metadata), Tags: jsonStrings(s.Tags), Notes: jsonStrings(s.Notes),
		}
	}
	return json.Marshal(out)
}

type jsonDeclaration struct {
	Opens    []Open          `json:"opens,omitempty"`
	ID       int             `json:"id"`
	World    string          `json:"world"`
	Realm    string          `json:"realm"`
	Theme    string          `json:"theme"`
	Section  []string        `json:"section"`
	Kind     string          `json:"kind"`
	Name     string          `json:"name"`
	Elements []jsonElement   `json:"elements"`
	Metadata []jsonMetadata  `json:"metadata"`
	Tags     []string        `json:"tags"`
	Notes    []string        `json:"notes"`
	Like     *ModelReference `json:"like,omitempty"`
	Doc      []string        `json:"doc"`
}

type jsonStatement struct {
	View     string         `json:"view,omitempty"`
	ID       int            `json:"id"`
	SchemaID int            `json:"schema_id"`
	OwnerID  int            `json:"owner_id"`
	Elements []jsonElement  `json:"elements"`
	Emphasis Emphasis       `json:"emphasis"`
	Metadata []jsonMetadata `json:"metadata"`
	Tags     []string       `json:"tags"`
	Notes    []string       `json:"notes"`
}

func jsonStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

type jsonMetadata struct {
	Name        string           `json:"name"`
	Value       string           `json:"value"`
	Annotations []jsonAnnotation `json:"annotations"`
}

type jsonAnnotation struct {
	Tags []string `json:"tags"`
	Text string   `json:"text"`
}

func jsonMetadataList(items []Metadata) []jsonMetadata {
	out := make([]jsonMetadata, len(items))
	for i, m := range items {
		annotations := make([]jsonAnnotation, len(m.Annotations))
		for j, a := range m.Annotations {
			annotations[j] = jsonAnnotation{Tags: jsonStrings(a.Tags), Text: a.Text}
		}
		out[i] = jsonMetadata{Name: m.Name, Value: m.Value, Annotations: annotations}
	}
	return out
}

type jsonOperator struct {
	Kind  string `json:"kind"`
	Label any    `json:"label,omitempty"`
}

type jsonElement struct {
	Keyword     string  `json:"keyword,omitempty"`
	Type        string  `json:"type"`
	Value       *string `json:"value,omitempty"`
	StatementID int     `json:"statement_id,omitempty"`
	Schema      string  `json:"schema,omitempty"`
	SchemaID    int     `json:"schema_id,omitempty"`
	Path        *Path   `json:"path,omitempty"`
	// An empty list or call requires elements: []; leaf elements omit the key.
	Elements    *[]jsonElement `json:"elements,omitempty"`
	Operators   []jsonOperator `json:"operators,omitempty"`
	Emphasis    Emphasis       `json:"emphasis,omitempty"`
	Uncertainty Uncertainty    `json:"uncertainty,omitempty"`
	Tags        []string       `json:"tags,omitempty"`
	Notes       []string       `json:"notes,omitempty"`
}

func jsonElements(items []Element) []jsonElement {
	out := make([]jsonElement, len(items))
	for i, e := range items {
		out[i] = projectJSONElement(e)
	}
	return out
}

func projectJSONElement(e Element) jsonElement {
	out := jsonElement{
		Keyword: e.Keyword, Type: e.Type, Emphasis: e.Emphasis, Uncertainty: e.Uncertainty, Tags: e.Tags, Notes: e.Notes,
	}
	switch e.Type {
	case "name", "text", "parameter", "resource":
		value := e.Value
		out.Value = &value
	case "statement":
		out.StatementID = e.StatementID
	case "path":
		out.Path = e.Path
	case "list", "relation_term", "application", "definition", "relation":
		children := jsonElements(e.Elements)
		out.Elements = &children
		out.Schema, out.SchemaID = e.Schema, e.SchemaID
	}
	for _, op := range e.Operators {
		label := op.Label
		if call, ok := label.(*Element); ok {
			label = projectJSONElement(*call)
		}
		out.Operators = append(out.Operators, jsonOperator{Kind: op.Kind, Label: label})
	}
	return out
}
