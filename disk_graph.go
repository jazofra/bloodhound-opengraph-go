package opengraph

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
)

// ProgressFunc is a callback for export progress reporting.
type ProgressFunc func(phase string, current, total int)

// DiskGraph is a disk-backed graph that stores nodes and edges in temporary
// NDJSON files.  Only node IDs are held in memory for deduplication, keeping
// memory usage bounded regardless of graph size.
//
// The caller must call Close() when done to release temporary files.
type DiskGraph struct {
	sourceKind string

	nodeIDs   map[string]struct{}
	edgeCount int

	nodeFile *os.File
	edgeFile *os.File
	nodeBuf  *bufio.Writer
	edgeBuf  *bufio.Writer

	mu sync.Mutex
}

// NewDiskGraph creates a new DiskGraph with temporary NDJSON storage.
func NewDiskGraph(sourceKind string) (*DiskGraph, error) {
	nf, err := os.CreateTemp("", "opengraph-nodes-*.ndjson")
	if err != nil {
		return nil, fmt.Errorf("create node temp file: %w", err)
	}
	ef, err := os.CreateTemp("", "opengraph-edges-*.ndjson")
	if err != nil {
		nf.Close()
		os.Remove(nf.Name())
		return nil, fmt.Errorf("create edge temp file: %w", err)
	}

	return &DiskGraph{
		sourceKind: sourceKind,
		nodeIDs:    make(map[string]struct{}),
		nodeFile:   nf,
		edgeFile:   ef,
		nodeBuf:    bufio.NewWriterSize(nf, 256*1024),
		edgeBuf:    bufio.NewWriterSize(ef, 256*1024),
	}, nil
}

// Close releases resources and removes temporary files.
func (g *DiskGraph) Close() error {
	g.mu.Lock()
	defer g.mu.Unlock()

	var firstErr error
	for _, f := range []*os.File{g.nodeFile, g.edgeFile} {
		if f != nil {
			name := f.Name()
			f.Close()
			if err := os.Remove(name); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	g.nodeIDs = nil
	return firstErr
}

func appendNDJSON(w *bufio.Writer, v interface{}) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	w.Write(data)     //nolint:errcheck
	w.WriteByte('\n') //nolint:errcheck
}

// AddNode adds a node, deduplicating by ID.
func (g *DiskGraph) AddNode(node *Node) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, exists := g.nodeIDs[node.ID]; exists {
		return
	}
	g.nodeIDs[node.ID] = struct{}{}
	appendNDJSON(g.nodeBuf, node)
}

// AddEdge appends an edge to the on-disk store.
func (g *DiskGraph) AddEdge(edge *Edge) {
	g.mu.Lock()
	defer g.mu.Unlock()
	appendNDJSON(g.edgeBuf, edge)
	g.edgeCount++
}

// GetNode looks up a node by ID.  Requires a linear scan of the temp file.
func (g *DiskGraph) GetNode(id string) (*Node, bool) {
	g.mu.Lock()
	if _, exists := g.nodeIDs[id]; !exists {
		g.mu.Unlock()
		return nil, false
	}
	g.nodeBuf.Flush() //nolint:errcheck
	name := g.nodeFile.Name()
	g.mu.Unlock()

	f, err := os.Open(name)
	if err != nil {
		return nil, false
	}
	defer f.Close()

	dec := json.NewDecoder(bufio.NewReader(f))
	for {
		var node Node
		if err := dec.Decode(&node); err != nil {
			return nil, false
		}
		if node.ID == id {
			return &node, true
		}
	}
}

// NodeCount returns the number of unique nodes.
func (g *DiskGraph) NodeCount() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.nodeIDs)
}

// EdgeCount returns the number of edges.
func (g *DiskGraph) EdgeCount() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.edgeCount
}

// ExportToFile exports the graph to a file (.json or .zip).
// Data is streamed from disk so peak memory stays low.
func (g *DiskGraph) ExportToFile(filename string) error {
	return g.ExportToFileWithProgress(filename, nil)
}

// ExportToFileWithProgress exports the graph with progress reporting.
func (g *DiskGraph) ExportToFileWithProgress(filename string, progress ProgressFunc) error {
	g.mu.Lock()
	g.nodeBuf.Flush() //nolint:errcheck
	g.edgeBuf.Flush() //nolint:errcheck
	nodeCount := len(g.nodeIDs)
	edgeCount := g.edgeCount
	nodeFileName := g.nodeFile.Name()
	edgeFileName := g.edgeFile.Name()
	g.mu.Unlock()

	return streamExport(filename, g.sourceKind, progress, nodeFileName, edgeFileName, nodeCount, edgeCount)
}

// ToJSON returns the graph as JSON bytes (loads everything into memory).
func (g *DiskGraph) ToJSON() ([]byte, error) {
	nodes, edges := g.getNodesAndEdges()
	payload := NewPayload(g.sourceKind, nodes, edges)
	return payload.JSON()
}

func (g *DiskGraph) getNodesAndEdges() ([]*Node, []*Edge) {
	g.mu.Lock()
	g.nodeBuf.Flush() //nolint:errcheck
	g.edgeBuf.Flush() //nolint:errcheck
	nodeFileName := g.nodeFile.Name()
	edgeFileName := g.edgeFile.Name()
	capNodes := len(g.nodeIDs)
	capEdges := g.edgeCount
	g.mu.Unlock()

	nodes := make([]*Node, 0, capNodes)
	if nf, err := os.Open(nodeFileName); err == nil {
		dec := json.NewDecoder(bufio.NewReaderSize(nf, 256*1024))
		for {
			var node Node
			if err := dec.Decode(&node); err != nil {
				break
			}
			n := node
			nodes = append(nodes, &n)
		}
		nf.Close()
	}

	edges := make([]*Edge, 0, capEdges)
	if ef, err := os.Open(edgeFileName); err == nil {
		dec := json.NewDecoder(bufio.NewReaderSize(ef, 256*1024))
		for {
			var edge Edge
			if err := dec.Decode(&edge); err != nil {
				break
			}
			e := edge
			edges = append(edges, &e)
		}
		ef.Close()
	}

	return nodes, edges
}

// streamExport handles the streaming JSON export to .json or .zip files.
func streamExport(filename, sourceKind string, progress ProgressFunc,
	nodeFileName, edgeFileName string, nodeCount, edgeCount int) error {

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	bufWriter := bufio.NewWriterSize(file, 64*1024)

	if isZipFile(filename) {
		if err := writeStreamingZip(bufWriter, sourceKind, progress, nodeFileName, edgeFileName, nodeCount, edgeCount); err != nil {
			return err
		}
	} else {
		if err := writeStreamingJSON(bufWriter, sourceKind, progress, nodeFileName, edgeFileName, nodeCount, edgeCount); err != nil {
			return err
		}
	}

	return bufWriter.Flush()
}

// writeStreamingJSON writes the graph as streaming JSON.
func writeStreamingJSON(w io.Writer, sourceKind string, progress ProgressFunc,
	nodeFileName, edgeFileName string, nodeCount, edgeCount int) error {

	if _, err := w.Write([]byte("{\n")); err != nil {
		return err
	}

	if sourceKind != "" {
		if _, err := fmt.Fprintf(w, "  \"metadata\": {\"source_kind\": %q},\n", sourceKind); err != nil {
			return err
		}
	}

	if _, err := w.Write([]byte("  \"graph\": {\n")); err != nil {
		return err
	}

	// Nodes
	if _, err := w.Write([]byte("    \"nodes\": [\n")); err != nil {
		return err
	}
	nf, err := os.Open(nodeFileName)
	if err != nil {
		return err
	}
	nIdx, err := streamArrayFromFile(w, nf, nodeCount, "Serializing nodes", progress)
	nf.Close()
	if err != nil {
		return err
	}
	if nIdx > 0 {
		w.Write([]byte("\n")) //nolint:errcheck
	}
	if _, err := w.Write([]byte("    ],\n")); err != nil {
		return err
	}

	// Edges
	if _, err := w.Write([]byte("    \"edges\": [\n")); err != nil {
		return err
	}
	ef, err := os.Open(edgeFileName)
	if err != nil {
		return err
	}
	eIdx, err := streamArrayFromFile(w, ef, edgeCount, "Serializing edges", progress)
	ef.Close()
	if err != nil {
		return err
	}
	if eIdx > 0 {
		w.Write([]byte("\n")) //nolint:errcheck
	}
	if _, err := w.Write([]byte("    ]\n")); err != nil {
		return err
	}

	if _, err := w.Write([]byte("  }\n}\n")); err != nil {
		return err
	}
	return nil
}

// streamArrayFromFile reads NDJSON lines from src and writes them as JSON array elements.
func streamArrayFromFile(w io.Writer, src *os.File, total int, phase string, progress ProgressFunc) (int, error) {
	dec := json.NewDecoder(bufio.NewReaderSize(src, 256*1024))
	reportInterval := progressInterval(total)
	idx := 0

	if progress != nil {
		progress(phase, 0, total)
	}

	for {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err == io.EOF {
			break
		} else if err != nil {
			return idx, err
		}

		if idx > 0 {
			if _, err := w.Write([]byte(",\n")); err != nil {
				return idx, err
			}
		}
		if _, err := w.Write([]byte("      ")); err != nil {
			return idx, err
		}
		if _, err := w.Write(raw); err != nil {
			return idx, err
		}

		idx++
		if progress != nil && reportInterval > 0 && idx%reportInterval == 0 {
			progress(phase, idx, total)
		}
	}

	if progress != nil {
		progress(phase, total, total)
	}
	return idx, nil
}

func progressInterval(total int) int {
	if total <= 0 {
		return 1
	}
	interval := total / 25
	if interval < 1 {
		interval = 1
	}
	return interval
}
