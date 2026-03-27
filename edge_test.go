package opengraph

import (
	"encoding/json"
	"testing"
)

func TestNewEdge(t *testing.T) {
	edge := NewEdge("a", "b", "HasAccess")
	if edge.Start.Value != "a" || edge.End.Value != "b" || edge.Kind != "HasAccess" {
		t.Errorf("unexpected edge: %+v", edge)
	}
}

func TestNewEdgeByName(t *testing.T) {
	edge := NewEdgeByName("userA", "shareB", "CanRead")
	if edge.Start.MatchBy != "name" || edge.End.MatchBy != "name" {
		t.Errorf("expected match_by 'name', got start=%q end=%q", edge.Start.MatchBy, edge.End.MatchBy)
	}
}

func TestNewEdgeByProperty(t *testing.T) {
	edge := NewEdgeByProperty("val1", "Kind1", "val2", "Kind2", "Related")
	if edge.Start.MatchBy != "property" || edge.Start.Kind != "Kind1" {
		t.Errorf("unexpected start: %+v", edge.Start)
	}
	if edge.End.MatchBy != "property" || edge.End.Kind != "Kind2" {
		t.Errorf("unexpected end: %+v", edge.End)
	}
}

func TestEdgeSetters(t *testing.T) {
	edge := NewEdge("a", "b", "Rel").
		SetStartMatchBy("name").
		SetEndMatchBy("property").
		SetStartKind("TypeA").
		SetEndKind("TypeB").
		SetProperty("weight", 5)

	if edge.Start.MatchBy != "name" {
		t.Errorf("expected start match_by 'name'")
	}
	if edge.End.MatchBy != "property" {
		t.Errorf("expected end match_by 'property'")
	}
	if edge.Start.Kind != "TypeA" {
		t.Errorf("expected start kind 'TypeA'")
	}
	if edge.End.Kind != "TypeB" {
		t.Errorf("expected end kind 'TypeB'")
	}
	if edge.Properties["weight"] != 5 {
		t.Errorf("expected weight 5")
	}
}

func TestEdgeMarshalJSON(t *testing.T) {
	edge := NewEdge("n1", "n2", "HasAccess")
	edge.SetProperty("perm", "read")

	data, err := json.Marshal(edge)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	start := parsed["start"].(map[string]interface{})
	if start["value"].(string) != "n1" {
		t.Errorf("expected start.value 'n1'")
	}

	end := parsed["end"].(map[string]interface{})
	if end["value"].(string) != "n2" {
		t.Errorf("expected end.value 'n2'")
	}

	if parsed["kind"].(string) != "HasAccess" {
		t.Errorf("expected kind 'HasAccess'")
	}
}

func TestEdgeUnmarshalJSON_Object(t *testing.T) {
	input := `{"start":{"value":"a","match_by":"id"},"end":{"value":"b"},"kind":"Related","properties":{"w":5}}`
	var edge Edge
	if err := json.Unmarshal([]byte(input), &edge); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if edge.Start.Value != "a" || edge.Start.MatchBy != "id" {
		t.Errorf("unexpected start: %+v", edge.Start)
	}
	if edge.End.Value != "b" {
		t.Errorf("unexpected end: %+v", edge.End)
	}
	if edge.Kind != "Related" {
		t.Errorf("expected kind 'Related'")
	}
}

func TestEdgeUnmarshalJSON_LegacyString(t *testing.T) {
	input := `{"start":"x","end":"y","kind":"Connected"}`
	var edge Edge
	if err := json.Unmarshal([]byte(input), &edge); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if edge.Start.Value != "x" || edge.End.Value != "y" {
		t.Errorf("expected start 'x' end 'y', got %q %q", edge.Start.Value, edge.End.Value)
	}
}

func TestEdgeUnmarshalJSON_LegacyID(t *testing.T) {
	input := `{"start":{"id":"m"},"end":{"id":"n"},"kind":"LegacyRelated"}`
	var edge Edge
	if err := json.Unmarshal([]byte(input), &edge); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if edge.Start.Value != "m" || edge.End.Value != "n" {
		t.Errorf("expected start 'm' end 'n', got %q %q", edge.Start.Value, edge.End.Value)
	}
}

func TestEdgeRoundTrip(t *testing.T) {
	original := NewEdgeByProperty("v1", "K1", "v2", "K2", "Rel")
	original.SetProperty("score", float64(42))

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded Edge
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.Start.Value != "v1" || decoded.Start.Kind != "K1" || decoded.Start.MatchBy != "property" {
		t.Errorf("start mismatch: %+v", decoded.Start)
	}
	if decoded.Kind != "Rel" {
		t.Errorf("kind mismatch")
	}
}
