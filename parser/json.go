package mitema

import (
	"encoding/json"
	"fmt"
)

// MarshalJSON encodes the interchange format in SPEC section 10. Keep this
// projection local to Tables: description keys also marshal Element directly.
func (t Tables) MarshalJSON() ([]byte, error) {
	out := struct {
		Declarations []jsonDeclaration `json:"declarations"`
		Statements   []any             `json:"statements"` // jsonStatement or jsonComment
	}{
		Declarations: make([]jsonDeclaration, len(t.Declarations)),
		Statements:   make([]any, 0, len(t.Statements)+len(t.Comments)),
	}
	for i, s := range t.Declarations {
		out.Declarations[i] = jsonDeclaration{
			Opens: s.Opens, ID: s.ID, World: s.World, Realm: s.Realm, Theme: s.Theme,
			Section: jsonStrings(s.Section),
			Kind:    s.Kind, Name: s.Name, Elements: jsonElements(s.Elements),
			Metadata: jsonMetadataList(s.Metadata), Tags: jsonStrings(s.Tags),
			Note: s.Note, Like: s.Like,
		}
	}
	next := 0
	appendStatements := func(end int) {
		for _, s := range t.Statements[next:end] {
			out.Statements = append(out.Statements, jsonStatement{
				ID: s.ID, SchemaID: s.SchemaID, OwnerID: s.OwnerID, Depth: s.Depth,
				ScopeOfApplication: s.ScopeOfApplication,
				Elements:           jsonElements(s.Elements), Emphasis: s.Emphasis,
				Metadata: jsonMetadataList(s.Metadata), Tags: jsonStrings(s.Tags), Note: s.Note,
			})
		}
		next = end
	}
	for i, c := range t.Comments {
		if c.OwnerID <= 0 || c.AfterStatements < next || c.AfterStatements > len(t.Statements) {
			return nil, fmt.Errorf("invalid owner or position for comment %d", i+1)
		}
		appendStatements(c.AfterStatements)
		out.Statements = append(out.Statements, jsonComment{Type: "comment", OwnerID: c.OwnerID, Depth: c.Depth, Text: c.Text})
	}
	appendStatements(len(t.Statements))
	return json.Marshal(out)
}

type jsonComment struct {
	Type    string `json:"type"`
	OwnerID int    `json:"owner_id"`
	Depth   int    `json:"depth"`
	Text    string `json:"text"`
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
	Note     string          `json:"note"`
	Like     *ModelReference `json:"like,omitempty"`
}

type jsonStatement struct {
	ScopeOfApplication string         `json:"scope_of_application,omitempty"`
	ID                 int            `json:"id"`
	SchemaID           int            `json:"schema_id"`
	OwnerID            int            `json:"owner_id"`
	Depth              int            `json:"depth"`
	Elements           []jsonElement  `json:"elements"`
	Emphasis           Emphasis       `json:"emphasis"`
	Metadata           []jsonMetadata `json:"metadata"`
	Tags               []string       `json:"tags"`
	Note               string         `json:"note"`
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
			annotations[j].Tags = jsonStrings(a.Tags)
			if a.Text != nil {
				annotations[j].Text = *a.Text
			}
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
	Note        string         `json:"note,omitempty"`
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
		Keyword: e.Keyword, Type: e.Type, Emphasis: e.Emphasis, Uncertainty: e.Uncertainty, Tags: e.Tags, Note: e.Note,
	}
	switch e.Type {
	case "name", "text", "parameter", "resource":
		value := e.Value
		out.Value = &value
	case "statement":
		out.StatementID = e.StatementID
	case "path":
		out.Path = e.Path
	case "list", "relation_term", "application", "definition", "relation", "mapping":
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
