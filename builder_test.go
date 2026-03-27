package opengraph

import (
	"sync"
	"testing"
)

func TestBuilderAddNode(t *testing.T) {
	b := NewBuilder("Test")
	b.AddNode(NewNode("n1", "TypeA"))
	b.AddNode(NewNode("n2", "TypeB"))

	if b.NodeCount() != 2 {
		t.Errorf("expected 2 nodes, got %d", b.NodeCount())
	}
}

func TestBuilderAddNode_Dedup(t *testing.T) {
	b := NewBuilder("Test")
	b.AddNode(NewNode("n1", "TypeA").SetProperty("name", "first"))
	b.AddNode(NewNode("n1", "TypeA").SetProperty("name", "second").SetProperty("extra", "value"))

	if b.NodeCount() != 1 {
		t.Errorf("expected 1 node after dedup, got %d", b.NodeCount())
	}

	node, ok := b.GetNode("n1")
	if !ok {
		t.Fatal("node not found")
	}
	// New value should win
	if node.GetStringProperty("name") != "second" {
		t.Errorf("expected name 'second', got %q", node.GetStringProperty("name"))
	}
	if node.GetStringProperty("extra") != "value" {
		t.Errorf("expected extra 'value'")
	}
}

func TestBuilderAddNode_MergeKinds(t *testing.T) {
	b := NewBuilder("Test")
	b.AddNode(NewNode("n1", "TypeA"))
	b.AddNode(NewNode("n1", "TypeB"))

	node, _ := b.GetNode("n1")
	if len(node.Kinds) != 2 {
		t.Errorf("expected 2 kinds after merge, got %d: %v", len(node.Kinds), node.Kinds)
	}
}

func TestBuilderEnsureNode(t *testing.T) {
	b := NewBuilder("Test")
	b.EnsureNode("n1", []string{"Type"}, map[string]interface{}{"name": "test"})

	node, ok := b.GetNode("n1")
	if !ok {
		t.Fatal("node not found")
	}
	if node.GetStringProperty("name") != "test" {
		t.Error("property not set")
	}
}

func TestBuilderAddEdge(t *testing.T) {
	b := NewBuilder("Test")
	b.AddEdge(NewEdge("a", "b", "Rel"))
	b.AddEdge(NewEdge("c", "d", "Rel"))

	if b.EdgeCount() != 2 {
		t.Errorf("expected 2 edges, got %d", b.EdgeCount())
	}
}

func TestBuilderAddEdge_Dedup(t *testing.T) {
	b := NewBuilder("Test")
	b.AddEdge(NewEdge("a", "b", "Rel"))
	b.AddEdge(NewEdge("a", "b", "Rel"))

	if b.EdgeCount() != 1 {
		t.Errorf("expected 1 edge after dedup, got %d", b.EdgeCount())
	}
}

func TestBuilderPayload(t *testing.T) {
	b := NewBuilder("TestSource")
	b.AddNode(NewNode("n1", "TypeA"))
	b.AddNode(NewNode("n2", "TypeB"))
	b.AddEdge(NewEdge("n1", "n2", "Related"))

	p := b.Payload()
	if p.Metadata.SourceKind != "TestSource" {
		t.Errorf("expected source_kind 'TestSource'")
	}
	if len(p.Graph.Nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(p.Graph.Nodes))
	}
	if len(p.Graph.Edges) != 1 {
		t.Errorf("expected 1 edge, got %d", len(p.Graph.Edges))
	}

	// Verify deterministic ordering
	if p.Graph.Nodes[0].ID != "n1" || p.Graph.Nodes[1].ID != "n2" {
		t.Errorf("nodes not sorted by ID")
	}
}

func TestBuilderConcurrency(t *testing.T) {
	b := NewBuilder("Test")
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := "node-" + string(rune('A'+i%26))
			b.AddNode(NewNode(id, "Type"))
			b.AddEdge(NewEdge(id, "target", "Rel"))
		}(i)
	}

	wg.Wait()

	// Should not panic and counts should be consistent
	if b.NodeCount() == 0 {
		t.Error("expected some nodes")
	}
	if b.EdgeCount() == 0 {
		t.Error("expected some edges")
	}
}
