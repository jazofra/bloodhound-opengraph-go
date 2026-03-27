package opengraph

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestWriteJSON(t *testing.T) {
	p := NewPayload("Test", []*Node{NewNode("n1", "TypeA")}, []*Edge{NewEdge("n1", "n2", "Rel")})

	var buf bytes.Buffer
	if err := WriteJSON(&buf, p); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	graph := parsed["graph"].(map[string]interface{})
	if len(graph["nodes"].([]interface{})) != 1 {
		t.Error("expected 1 node")
	}
}

func TestReadFrom(t *testing.T) {
	input := `{
		"metadata": {"source_kind": "Test"},
		"graph": {
			"nodes": [{"id": "n1", "kinds": ["Type"]}],
			"edges": [{"start": {"value": "n1"}, "end": {"value": "n2"}, "kind": "Rel"}]
		}
	}`

	p, err := ReadFrom(bytes.NewReader([]byte(input)))
	if err != nil {
		t.Fatalf("ReadFrom: %v", err)
	}

	if p.Metadata.SourceKind != "Test" {
		t.Errorf("expected source_kind 'Test'")
	}
	if len(p.Graph.Nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(p.Graph.Nodes))
	}
	if len(p.Graph.Edges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(p.Graph.Edges))
	}
}

func TestExportAndReadJSONFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.json")

	p := NewPayload("Test", []*Node{NewNode("n1", "TypeA")}, []*Edge{NewEdge("n1", "n2", "Rel")})

	if err := ExportToFile(filePath, p); err != nil {
		t.Fatalf("export: %v", err)
	}

	p2, err := ReadFromFile(filePath)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	if p2.Metadata.SourceKind != "Test" {
		t.Errorf("source_kind mismatch")
	}
	if len(p2.Graph.Nodes) != 1 || p2.Graph.Nodes[0].ID != "n1" {
		t.Errorf("node mismatch")
	}
}

func TestExportAndReadZipFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.zip")

	p := NewPayload("Test",
		[]*Node{NewNode("n1", "TypeA"), NewNode("n2", "TypeB")},
		[]*Edge{NewEdge("n1", "n2", "Rel")},
	)

	if err := ExportToFile(filePath, p); err != nil {
		t.Fatalf("export: %v", err)
	}

	p2, err := ReadFromFile(filePath)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	if len(p2.Graph.Nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(p2.Graph.Nodes))
	}
	if len(p2.Graph.Edges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(p2.Graph.Edges))
	}
}
