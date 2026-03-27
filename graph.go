package opengraph

import (
	"encoding/json"
)

// Metadata holds optional metadata for the OpenGraph payload.
type Metadata struct {
	SourceKind string `json:"source_kind,omitempty"`
}

// GraphData holds the nodes and edges of the graph.
type GraphData struct {
	Nodes []*Node `json:"nodes"`
	Edges []*Edge `json:"edges"`
}

// Payload represents a complete BloodHound OpenGraph JSON payload.
//
//	{
//	  "metadata": { "source_kind": "..." },
//	  "graph": { "nodes": [...], "edges": [...] }
//	}
type Payload struct {
	Metadata *Metadata `json:"metadata,omitempty"`
	Graph    GraphData `json:"graph"`
}

// NewPayload creates a Payload with the given source kind, nodes, and edges.
func NewPayload(sourceKind string, nodes []*Node, edges []*Edge) *Payload {
	p := &Payload{
		Graph: GraphData{
			Nodes: nodes,
			Edges: edges,
		},
	}
	if sourceKind != "" {
		p.Metadata = &Metadata{SourceKind: sourceKind}
	}
	// Ensure non-nil slices for JSON marshaling
	if p.Graph.Nodes == nil {
		p.Graph.Nodes = make([]*Node, 0)
	}
	if p.Graph.Edges == nil {
		p.Graph.Edges = make([]*Edge, 0)
	}
	return p
}

// JSON returns the payload as pretty-printed JSON bytes.
func (p *Payload) JSON() ([]byte, error) {
	return json.MarshalIndent(p, "", "  ")
}
