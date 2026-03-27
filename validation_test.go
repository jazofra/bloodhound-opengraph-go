package opengraph

import (
	"strings"
	"testing"
)

func TestValidateNode_Valid(t *testing.T) {
	node := NewNode("n1", "TypeA", "TypeB")
	node.SetProperty("name", "test")
	if err := ValidateNode(node); err != nil {
		t.Errorf("expected valid, got: %v", err)
	}
}

func TestValidateNode_EmptyID(t *testing.T) {
	node := NewNode("", "Type")
	if err := ValidateNode(node); err == nil {
		t.Error("expected error for empty id")
	}
}

func TestValidateNode_NoKinds(t *testing.T) {
	node := &Node{ID: "n1"}
	if err := ValidateNode(node); err == nil {
		t.Error("expected error for no kinds")
	}
}

func TestValidateNode_TooManyKinds(t *testing.T) {
	node := NewNode("n1", "A", "B", "C", "D")
	if err := ValidateNode(node); err == nil {
		t.Error("expected error for >3 kinds")
	}
}

func TestValidateNode_InvalidKindFormat(t *testing.T) {
	node := NewNode("n1", "Has-Dash")
	if err := ValidateNode(node); err == nil {
		t.Error("expected error for invalid kind format")
	}
}

func TestValidateEdge_Valid(t *testing.T) {
	edge := NewEdge("a", "b", "HasAccess")
	if err := ValidateEdge(edge); err != nil {
		t.Errorf("expected valid, got: %v", err)
	}
}

func TestValidateEdge_EmptyKind(t *testing.T) {
	edge := NewEdge("a", "b", "")
	if err := ValidateEdge(edge); err == nil {
		t.Error("expected error for empty kind")
	}
}

func TestValidateEdge_InvalidKindFormat(t *testing.T) {
	edge := NewEdge("a", "b", "Has Space")
	if err := ValidateEdge(edge); err == nil {
		t.Error("expected error for invalid kind with space")
	}
}

func TestValidateEdge_EmptyStartValue(t *testing.T) {
	edge := &Edge{End: EdgeEndpoint{Value: "b"}, Kind: "Rel"}
	if err := ValidateEdge(edge); err == nil {
		t.Error("expected error for empty start value")
	}
}

func TestValidateProperties_Valid(t *testing.T) {
	props := map[string]interface{}{
		"name":  "test",
		"count": 42,
		"flag":  true,
		"tags":  []interface{}{"a", "b"},
	}
	if err := ValidateProperties(props); err != nil {
		t.Errorf("expected valid, got: %v", err)
	}
}

func TestValidateProperties_UppercaseKey(t *testing.T) {
	props := map[string]interface{}{"Name": "test"}
	err := ValidateProperties(props)
	if err == nil {
		t.Error("expected error for uppercase key")
	}
	if !strings.Contains(err.Error(), "lowercase") {
		t.Errorf("expected 'lowercase' in error, got: %v", err)
	}
}

func TestValidateProperties_ReservedObjectID(t *testing.T) {
	props := map[string]interface{}{"objectid": "abc"}
	err := ValidateProperties(props)
	if err == nil {
		t.Error("expected error for reserved objectid")
	}
}

func TestValidateProperties_NestedObject(t *testing.T) {
	props := map[string]interface{}{
		"nested": map[string]interface{}{"key": "val"},
	}
	err := ValidateProperties(props)
	if err == nil {
		t.Error("expected error for nested object")
	}
}

func TestValidateProperties_NilValue(t *testing.T) {
	props := map[string]interface{}{"key": nil}
	if err := ValidateProperties(props); err != nil {
		t.Errorf("expected nil value to be valid, got: %v", err)
	}
}

func TestValidateProperties_EmptyArray(t *testing.T) {
	props := map[string]interface{}{"tags": []interface{}{}}
	if err := ValidateProperties(props); err != nil {
		t.Errorf("expected empty array to be valid, got: %v", err)
	}
}

func TestValidateProperties_HeterogeneousArray(t *testing.T) {
	props := map[string]interface{}{
		"mixed": []interface{}{"a", 1},
	}
	err := ValidateProperties(props)
	if err == nil {
		t.Error("expected error for heterogeneous array")
	}
}
