package opengraph

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestDiskGraph(t *testing.T) {
	g, err := NewDiskGraph("TestSource")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer g.Close()

	g.AddNode(NewNode("n1", "TypeA").SetProperty("name", "Node1"))
	g.AddNode(NewNode("n2", "TypeB"))
	g.AddEdge(NewEdge("n1", "n2", "Related"))

	if g.NodeCount() != 2 {
		t.Errorf("expected 2 nodes, got %d", g.NodeCount())
	}
	if g.EdgeCount() != 1 {
		t.Errorf("expected 1 edge, got %d", g.EdgeCount())
	}
}

func TestDiskGraph_NodeDedup(t *testing.T) {
	g, err := NewDiskGraph("Test")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer g.Close()

	g.AddNode(NewNode("n1", "TypeA"))
	g.AddNode(NewNode("n1", "TypeA")) // dup

	if g.NodeCount() != 1 {
		t.Errorf("expected 1 node after dedup, got %d", g.NodeCount())
	}
}

func TestDiskGraph_GetNode(t *testing.T) {
	g, err := NewDiskGraph("Test")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer g.Close()

	g.AddNode(NewNode("n1", "TypeA").SetProperty("name", "test"))

	node, ok := g.GetNode("n1")
	if !ok {
		t.Fatal("node not found")
	}
	if node.GetStringProperty("name") != "test" {
		t.Errorf("expected name 'test'")
	}

	_, ok = g.GetNode("missing")
	if ok {
		t.Error("expected missing node to not be found")
	}
}

func TestDiskGraph_ToJSON(t *testing.T) {
	g, err := NewDiskGraph("TestSource")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer g.Close()

	g.AddNode(NewNode("n1", "TypeA"))
	g.AddEdge(NewEdge("n1", "n2", "Rel"))

	data, err := g.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON: %v", err)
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
	nodes := graph["nodes"].([]interface{})
	if len(nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(nodes))
	}
}

func TestDiskGraph_ExportToFile(t *testing.T) {
	g, err := NewDiskGraph("TestSource")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer g.Close()

	for i := 0; i < 10; i++ {
		g.AddNode(NewNode("n"+string(rune('0'+i)), "Type"))
	}
	for i := 0; i < 5; i++ {
		g.AddEdge(NewEdge("n"+string(rune('0'+i)), "n"+string(rune('0'+(i+1)%10)), "Rel"))
	}

	tmpDir := t.TempDir()

	// JSON export
	jsonFile := filepath.Join(tmpDir, "test.json")
	if err := g.ExportToFile(jsonFile); err != nil {
		t.Fatalf("export JSON: %v", err)
	}

	p, err := ReadFromFile(jsonFile)
	if err != nil {
		t.Fatalf("read JSON: %v", err)
	}
	if len(p.Graph.Nodes) != 10 {
		t.Errorf("expected 10 nodes, got %d", len(p.Graph.Nodes))
	}
	if len(p.Graph.Edges) != 5 {
		t.Errorf("expected 5 edges, got %d", len(p.Graph.Edges))
	}

	// ZIP export
	zipFile := filepath.Join(tmpDir, "test.zip")
	if err := g.ExportToFile(zipFile); err != nil {
		t.Fatalf("export ZIP: %v", err)
	}

	pz, err := ReadFromFile(zipFile)
	if err != nil {
		t.Fatalf("read ZIP: %v", err)
	}
	if len(pz.Graph.Nodes) != 10 {
		t.Errorf("expected 10 nodes from ZIP, got %d", len(pz.Graph.Nodes))
	}
}
