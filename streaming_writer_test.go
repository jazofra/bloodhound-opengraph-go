package opengraph

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingWriter(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.json")

	w, err := NewStreamingWriter(filePath, "TestSource")
	if err != nil {
		t.Fatalf("create writer: %v", err)
	}

	// Write nodes
	if err := w.WriteNode(NewNode("n1", "TypeA").SetProperty("name", "Node1")); err != nil {
		t.Fatalf("write node: %v", err)
	}
	if err := w.WriteNode(NewNode("n2", "TypeB")); err != nil {
		t.Fatalf("write node: %v", err)
	}

	// Write edges
	if err := w.WriteEdge(NewEdge("n1", "n2", "Related")); err != nil {
		t.Fatalf("write edge: %v", err)
	}

	if err := w.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	nodes, edges := w.Stats()
	if nodes != 2 {
		t.Errorf("expected 2 nodes, got %d", nodes)
	}
	if edges != 1 {
		t.Errorf("expected 1 edge, got %d", edges)
	}

	// Verify output is valid JSON
	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("read file: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	metadata := parsed["metadata"].(map[string]interface{})
	if metadata["source_kind"].(string) != "TestSource" {
		t.Errorf("expected source_kind 'TestSource'")
	}

	graph := parsed["graph"].(map[string]interface{})
	graphNodes := graph["nodes"].([]interface{})
	if len(graphNodes) != 2 {
		t.Errorf("expected 2 nodes in output, got %d", len(graphNodes))
	}
}

func TestStreamingWriter_EdgeDedup(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "dedup.json")

	w, err := NewStreamingWriter(filePath, "Test")
	if err != nil {
		t.Fatalf("create writer: %v", err)
	}

	edge := NewEdge("a", "b", "Rel")
	w.WriteEdge(edge)
	w.WriteEdge(edge) // duplicate
	w.Close()

	_, edges := w.Stats()
	if edges != 1 {
		t.Errorf("expected 1 edge after dedup, got %d", edges)
	}
}

func TestStreamingWriter_NilEdge(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "nil.json")

	w, err := NewStreamingWriter(filePath, "Test")
	if err != nil {
		t.Fatalf("create writer: %v", err)
	}

	if err := w.WriteEdge(nil); err != nil {
		t.Errorf("nil edge should not error: %v", err)
	}
	w.Close()
}

func TestStreamingWriter_NodesAfterEdges(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "order.json")

	w, err := NewStreamingWriter(filePath, "Test")
	if err != nil {
		t.Fatalf("create writer: %v", err)
	}
	defer w.Close()

	w.WriteEdge(NewEdge("a", "b", "Rel"))
	err = w.WriteNode(NewNode("n1", "Type"))
	if err == nil {
		t.Error("expected error writing node after edge")
	}
}

func TestStreamingWriter_FilePath(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "path.json")

	w, err := NewStreamingWriter(filePath, "Test")
	if err != nil {
		t.Fatalf("create writer: %v", err)
	}
	defer w.Close()

	if w.FilePath() != filePath {
		t.Errorf("expected path %q, got %q", filePath, w.FilePath())
	}
}
