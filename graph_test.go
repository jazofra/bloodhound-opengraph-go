package opengraph

import (
	"encoding/json"
	"testing"
)

func TestNewPayload(t *testing.T) {
	nodes := []*Node{NewNode("n1", "TypeA")}
	edges := []*Edge{NewEdge("n1", "n2", "Rel")}
	p := NewPayload("TestSource", nodes, edges)

	if p.Metadata == nil || p.Metadata.SourceKind != "TestSource" {
		t.Errorf("expected source_kind 'TestSource'")
	}
	if len(p.Graph.Nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(p.Graph.Nodes))
	}
	if len(p.Graph.Edges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(p.Graph.Edges))
	}
}

func TestNewPayload_EmptySourceKind(t *testing.T) {
	p := NewPayload("", nil, nil)
	if p.Metadata != nil {
		t.Error("expected nil metadata for empty source kind")
	}
	if p.Graph.Nodes == nil || p.Graph.Edges == nil {
		t.Error("expected non-nil slices")
	}
}

func TestPayloadJSON(t *testing.T) {
	nodes := []*Node{
		NewNode("n1", "TypeA"),
		NewNode("n2", "TypeB"),
	}
	edges := []*Edge{NewEdge("n1", "n2", "Related")}
	p := NewPayload("Test", nodes, edges)

	data, err := p.JSON()
	if err != nil {
		t.Fatalf("JSON: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	metadata := parsed["metadata"].(map[string]interface{})
	if metadata["source_kind"].(string) != "Test" {
		t.Errorf("expected source_kind 'Test'")
	}

	graph := parsed["graph"].(map[string]interface{})
	graphNodes := graph["nodes"].([]interface{})
	if len(graphNodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(graphNodes))
	}

	graphEdges := graph["edges"].([]interface{})
	if len(graphEdges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(graphEdges))
	}
}
