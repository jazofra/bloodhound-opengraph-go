package opengraph

import (
	"encoding/json"
	"testing"
)

func TestNewNode(t *testing.T) {
	node := NewNode("test-id", "TypeA", "TypeB")
	if node.ID != "test-id" {
		t.Errorf("expected id 'test-id', got %q", node.ID)
	}
	if len(node.Kinds) != 2 || node.Kinds[0] != "TypeA" || node.Kinds[1] != "TypeB" {
		t.Errorf("expected kinds [TypeA TypeB], got %v", node.Kinds)
	}
}

func TestNodeSetProperty(t *testing.T) {
	node := NewNode("n1", "T").SetProperty("name", "foo").SetProperty("count", 42)
	if node.GetStringProperty("name") != "foo" {
		t.Errorf("expected name 'foo', got %q", node.GetStringProperty("name"))
	}
	val, ok := node.GetProperty("count")
	if !ok || val != 42 {
		t.Errorf("expected count 42, got %v", val)
	}
	if node.GetStringProperty("missing") != "" {
		t.Error("expected empty string for missing property")
	}
}

func TestNodeMarshalJSON(t *testing.T) {
	node := NewNode("n1", "NetworkShare", "Base")
	node.SetProperty("name", "Share1")

	data, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if parsed["id"].(string) != "n1" {
		t.Errorf("expected id 'n1', got %v", parsed["id"])
	}

	kinds := parsed["kinds"].([]interface{})
	if len(kinds) != 2 || kinds[0].(string) != "NetworkShare" || kinds[1].(string) != "Base" {
		t.Errorf("unexpected kinds: %v", kinds)
	}

	props := parsed["properties"].(map[string]interface{})
	if props["name"].(string) != "Share1" {
		t.Errorf("expected name 'Share1', got %v", props["name"])
	}
}

func TestNodeUnmarshalJSON_Kinds(t *testing.T) {
	input := `{"id":"n1","kinds":["TypeA","TypeB"],"properties":{"key":"value"}}`
	var node Node
	if err := json.Unmarshal([]byte(input), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if node.ID != "n1" {
		t.Errorf("expected id 'n1', got %q", node.ID)
	}
	if len(node.Kinds) != 2 || node.Kinds[0] != "TypeA" || node.Kinds[1] != "TypeB" {
		t.Errorf("expected kinds [TypeA TypeB], got %v", node.Kinds)
	}
}

func TestNodeUnmarshalJSON_LegacyKind(t *testing.T) {
	input := `{"id":"n2","kind":"SingleType","properties":{}}`
	var node Node
	if err := json.Unmarshal([]byte(input), &node); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(node.Kinds) != 1 || node.Kinds[0] != "SingleType" {
		t.Errorf("expected kinds [SingleType], got %v", node.Kinds)
	}
}

func TestNodeRoundTrip(t *testing.T) {
	original := NewNode("rt1", "Type1", "Type2")
	original.SetProperty("name", "test")
	original.SetProperty("count", float64(10))

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded Node
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if decoded.ID != original.ID {
		t.Errorf("ID mismatch: %q vs %q", decoded.ID, original.ID)
	}
	if len(decoded.Kinds) != len(original.Kinds) {
		t.Errorf("kinds length mismatch")
	}
	if decoded.GetStringProperty("name") != "test" {
		t.Errorf("property mismatch")
	}
}
