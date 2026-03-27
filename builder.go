package opengraph

import (
	"sort"
	"sync"
)

// Builder is a thread-safe, in-memory graph builder with node and edge
// deduplication.  Suitable for small-to-medium graphs where all data fits
// comfortably in memory.
//
// Nodes are deduplicated by ID; adding a node with an existing ID merges
// properties (new values overwrite old ones).
// Edges are deduplicated by the tuple (start.value, end.value, kind).
type Builder struct {
	sourceKind string
	nodes      map[string]*Node
	edges      []*Edge
	edgeKeys   map[string]bool
	mu         sync.RWMutex
}

// NewBuilder creates a new in-memory Builder.
func NewBuilder(sourceKind string) *Builder {
	return &Builder{
		sourceKind: sourceKind,
		nodes:      make(map[string]*Node),
		edges:      make([]*Edge, 0),
		edgeKeys:   make(map[string]bool),
	}
}

// AddNode adds a node, deduplicating by ID. If a node with the same ID
// already exists, its properties are merged (new values win).
func (b *Builder) AddNode(node *Node) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if existing, ok := b.nodes[node.ID]; ok {
		// Merge properties
		if existing.Properties == nil {
			existing.Properties = make(map[string]interface{})
		}
		for k, v := range node.Properties {
			existing.Properties[k] = v
		}
		// Merge kinds (keep unique, preserve order)
		seen := make(map[string]bool, len(existing.Kinds))
		for _, k := range existing.Kinds {
			seen[k] = true
		}
		for _, k := range node.Kinds {
			if !seen[k] {
				existing.Kinds = append(existing.Kinds, k)
				seen[k] = true
			}
		}
	} else {
		// Clone to avoid external mutation
		n := &Node{
			ID:    node.ID,
			Kinds: make([]string, len(node.Kinds)),
		}
		copy(n.Kinds, node.Kinds)
		if len(node.Properties) > 0 {
			n.Properties = make(map[string]interface{}, len(node.Properties))
			for k, v := range node.Properties {
				n.Properties[k] = v
			}
		}
		b.nodes[node.ID] = n
	}
}

// EnsureNode is a convenience method that adds or updates a node.
func (b *Builder) EnsureNode(id string, kinds []string, props map[string]interface{}) {
	node := &Node{
		ID:         id,
		Kinds:      kinds,
		Properties: props,
	}
	b.AddNode(node)
}

// AddEdge adds an edge, deduplicating by (start.value, end.value, kind).
func (b *Builder) AddEdge(edge *Edge) {
	b.mu.Lock()
	defer b.mu.Unlock()

	key := edge.Start.Value + "|" + edge.End.Value + "|" + edge.Kind
	if b.edgeKeys[key] {
		return
	}
	b.edgeKeys[key] = true
	b.edges = append(b.edges, edge)
}

// GetNode returns a node by ID.
func (b *Builder) GetNode(id string) (*Node, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	n, ok := b.nodes[id]
	return n, ok
}

// NodeCount returns the number of unique nodes.
func (b *Builder) NodeCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.nodes)
}

// EdgeCount returns the number of unique edges.
func (b *Builder) EdgeCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.edges)
}

// Payload returns a snapshot of the graph as a Payload.
// Nodes are sorted by ID for deterministic output.
func (b *Builder) Payload() *Payload {
	b.mu.RLock()
	defer b.mu.RUnlock()

	nodes := make([]*Node, 0, len(b.nodes))
	for _, n := range b.nodes {
		nodes = append(nodes, n)
	}
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].ID < nodes[j].ID
	})

	edges := make([]*Edge, len(b.edges))
	copy(edges, b.edges)

	return NewPayload(b.sourceKind, nodes, edges)
}

// ExportToFile exports the graph to a file (.json or .zip).
func (b *Builder) ExportToFile(filename string) error {
	return ExportToFile(filename, b.Payload())
}
