package opengraph

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// StreamingWriter writes BloodHound OpenGraph JSON directly to a file,
// one node/edge at a time.  This is ideal for large datasets where you
// want to avoid holding the entire graph in memory.
//
// Nodes must be written before edges.  After calling WriteEdge for the
// first time, WriteNode will return an error.
// Edges are deduplicated by full JSON content (identical edges including
// properties are skipped).
type StreamingWriter struct {
	file       *os.File
	mu         sync.Mutex
	nodeCount  int
	edgeCount  int
	firstNode  bool
	firstEdge  bool
	inEdges    bool
	filePath   string
	seenEdges  map[string]bool
	sourceKind string
}

// NewStreamingWriter creates a new StreamingWriter that writes to filePath.
func NewStreamingWriter(filePath string, sourceKind string) (*StreamingWriter, error) {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create directory: %w", err)
	}

	file, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("create file: %w", err)
	}

	w := &StreamingWriter{
		file:       file,
		firstNode:  true,
		firstEdge:  true,
		filePath:   filePath,
		seenEdges:  make(map[string]bool),
		sourceKind: sourceKind,
	}

	if err := w.writeHeader(); err != nil {
		file.Close()
		return nil, err
	}

	return w, nil
}

func (w *StreamingWriter) writeHeader() error {
	header := "{\n"
	if w.sourceKind != "" {
		header += fmt.Sprintf("  \"metadata\": {\"source_kind\": %q},\n", w.sourceKind)
	}
	header += "  \"graph\": {\n    \"nodes\": [\n"
	_, err := w.file.WriteString(header)
	return err
}

// WriteNode writes a single node to the output.
func (w *StreamingWriter) WriteNode(node *Node) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.inEdges {
		return fmt.Errorf("cannot write nodes after edges have started")
	}

	if !w.firstNode {
		if _, err := w.file.WriteString(",\n"); err != nil {
			return err
		}
	}
	w.firstNode = false

	data, err := json.Marshal(node)
	if err != nil {
		return err
	}

	if _, err := w.file.WriteString("      "); err != nil {
		return err
	}
	if _, err := w.file.Write(data); err != nil {
		return err
	}

	w.nodeCount++
	return nil
}

// WriteEdge writes a single edge to the output.
// Duplicate edges (by full JSON content) are silently skipped.
// Nil edges are silently skipped.
func (w *StreamingWriter) WriteEdge(edge *Edge) error {
	if edge == nil {
		return nil
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	// Deduplicate by full JSON content
	edgeJSON, err := json.Marshal(edge)
	if err != nil {
		return err
	}
	edgeKey := string(edgeJSON)
	if w.seenEdges[edgeKey] {
		return nil
	}
	w.seenEdges[edgeKey] = true

	if !w.inEdges {
		if err := w.transitionToEdges(); err != nil {
			return err
		}
	}

	if !w.firstEdge {
		if _, err := w.file.WriteString(",\n"); err != nil {
			return err
		}
	}
	w.firstEdge = false

	if _, err := w.file.WriteString("      "); err != nil {
		return err
	}
	if _, err := w.file.Write(edgeJSON); err != nil {
		return err
	}

	w.edgeCount++
	return nil
}

func (w *StreamingWriter) transitionToEdges() error {
	_, err := w.file.WriteString("\n    ],\n    \"edges\": [\n")
	if err != nil {
		return err
	}
	w.inEdges = true
	return nil
}

// Close finalizes the JSON structure and closes the file.
func (w *StreamingWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if !w.inEdges {
		if err := w.transitionToEdges(); err != nil {
			return err
		}
	}

	footer := "\n    ]\n  }\n}\n"
	if _, err := w.file.WriteString(footer); err != nil {
		return err
	}

	return w.file.Close()
}

// Stats returns the number of nodes and edges written.
func (w *StreamingWriter) Stats() (nodes, edges int) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.nodeCount, w.edgeCount
}

// FilePath returns the path to the output file.
func (w *StreamingWriter) FilePath() string {
	return w.filePath
}
