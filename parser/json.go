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
			Section: s.Section, Subsections: jsonStrings(s.Subsections),
			Kind: s.Kind, Name: s.Name, Elements: jsonElements(s.Elements),
			Metadata: jsonMetadataList(s.Metadata), Tags: jsonStrings(s.Tags),
			Notes: jsonStrings(s.Notes), Like: s.Like, Doc: jsonStrings(s.Doc),
		}
	}
	for i, s := range t.Statements {
		out.Statements[i] = jsonStatement{
			ID: s.ID, OwnerID: s.OwnerID, SchemaID: s.SchemaID,
			Elements: jsonElements(s.Elements), Status: s.Status, Emphasis: s.Emphasis,
			Metadata: jsonMetadataList(s.Metadata), Tags: jsonStrings(s.Tags), Notes: jsonStrings(s.Notes),
		}
	}
	return json.Marshal(out)
}

type jsonDeclaration struct {
	Opens       []Open         `json:"opens,omitempty"`
	ID          int            `json:"id"`
	World       string         `json:"world"`
	Realm       string         `json:"realm"`
	Theme       string         `json:"theme"`
	Section     string         `json:"section"`
	Subsections []string       `json:"subsections"`
	Kind        string         `json:"kind"`
	Name        string         `json:"name"`
	Elements    []jsonElement  `json:"elements"`
	Metadata    []jsonMetadata `json:"metadata"`
	Tags        []string       `json:"tags"`
	Notes       []string       `json:"notes"`
	Like        string         `json:"like"`
	Doc         []string       `json:"doc"`
}

type jsonStatement struct {
	ID       int            `json:"id"`
	OwnerID  int            `json:"owner_id"`
	SchemaID int            `json:"schema_id"`
	Elements []jsonElement  `json:"elements"`
	Status   string         `json:"status"`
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
	Kind    string `json:"kind"`
	Negated bool   `json:"negated"`
	Label   string `json:"label,omitempty"`
}

type jsonElement struct {
	Keyword         string   `json:"keyword,omitempty"`
	Type            string   `json:"type"`
	Value           *string  `json:"value,omitempty"`
	StatementID     int      `json:"statement_id,omitempty"`
	Schema          string   `json:"schema,omitempty"`
	AppliedSchemaID int      `json:"applied_schema_id,omitempty"`
	Path            []string `json:"path,omitempty"`
	PathWorld       string   `json:"path_world,omitempty"`
	PathRealm       string   `json:"path_realm,omitempty"`
	// An empty list or call requires elements: []; leaf elements omit the key.
	Elements          *[]jsonElement      `json:"elements,omitempty"`
	Operators         []jsonOperator      `json:"operators,omitempty"`
	LabelApplications map[int]jsonElement `json:"label_applications,omitempty"`
	Emphasis          Emphasis            `json:"emphasis,omitempty"`
	Uncertain         bool                `json:"uncertain,omitempty"`
	Tags              []string            `json:"tags,omitempty"`
	Notes             []string            `json:"notes,omitempty"`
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
		Keyword: e.Keyword, Type: e.Type, Emphasis: e.Emphasis, Uncertain: e.Uncertain, Tags: e.Tags, Notes: e.Notes,
	}
	switch e.Type {
	case "name", "text", "parameter":
		value := e.Value
		out.Value = &value
	case "statement":
		out.StatementID = e.StatementID
	case "path":
		out.Path, out.PathWorld, out.PathRealm = e.Path, e.PathWorld, e.PathRealm
	case "list", "nominalization", "application", "definition", "relation":
		children := jsonElements(e.Elements)
		out.Elements = &children
		out.Schema, out.AppliedSchemaID, out.Path = e.Schema, e.AppliedSchemaID, e.Path
	}
	for _, op := range e.Operators {
		out.Operators = append(out.Operators, jsonOperator{Kind: op.Kind, Negated: op.Negated, Label: op.Label})
	}
	if len(e.LabelApplications) > 0 {
		out.LabelApplications = make(map[int]jsonElement, len(e.LabelApplications))
		for i, label := range e.LabelApplications {
			out.LabelApplications[i] = projectJSONElement(label)
		}
	}
	return out
}
