package opengraph

import (
	"archive/zip"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// WriteJSON writes the payload as formatted JSON to w.
func WriteJSON(w io.Writer, payload *Payload) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}

// WriteJSONFile writes the payload to a JSON file.
func WriteJSONFile(filename string, payload *Payload) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	bw := bufio.NewWriter(f)
	if err := WriteJSON(bw, payload); err != nil {
		return err
	}
	return bw.Flush()
}

// WriteZipFile writes the payload as a JSON file inside a ZIP archive.
func WriteZipFile(filename string, payload *Payload) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	bw := bufio.NewWriter(f)
	zw := zip.NewWriter(bw)

	baseName := filepath.Base(filename)
	jsonName := strings.TrimSuffix(baseName, ".zip")
	if !strings.HasSuffix(jsonName, ".json") {
		jsonName += ".json"
	}

	header := &zip.FileHeader{
		Name:   jsonName,
		Method: zip.Deflate,
	}
	entryWriter, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}

	if err := WriteJSON(entryWriter, payload); err != nil {
		return err
	}

	if err := zw.Close(); err != nil {
		return err
	}
	return bw.Flush()
}

// ExportToFile writes the payload to a file. If the filename ends with .zip,
// the output is ZIP-compressed; otherwise it is plain JSON.
func ExportToFile(filename string, payload *Payload) error {
	if isZipFile(filename) {
		return WriteZipFile(filename, payload)
	}
	return WriteJSONFile(filename, payload)
}

// ReadFrom reads a Payload from a JSON reader.
func ReadFrom(r io.Reader) (*Payload, error) {
	var p Payload
	dec := json.NewDecoder(r)
	if err := dec.Decode(&p); err != nil {
		return nil, err
	}
	if p.Graph.Nodes == nil {
		p.Graph.Nodes = make([]*Node, 0)
	}
	if p.Graph.Edges == nil {
		p.Graph.Edges = make([]*Edge, 0)
	}
	return &p, nil
}

// ReadFromFile reads a Payload from a .json or .zip file.
func ReadFromFile(filename string) (*Payload, error) {
	if isZipFile(filename) {
		return readFromZipFile(filename)
	}

	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ReadFrom(f)
}

func readFromZipFile(filename string) (*Payload, error) {
	zr, err := zip.OpenReader(filename)
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}
	defer zr.Close()

	for _, entry := range zr.File {
		if strings.HasSuffix(strings.ToLower(entry.Name), ".json") {
			rc, err := entry.Open()
			if err != nil {
				return nil, fmt.Errorf("open zip entry %s: %w", entry.Name, err)
			}
			defer rc.Close()
			return ReadFrom(rc)
		}
	}

	return nil, fmt.Errorf("no .json file found in zip archive")
}

func isZipFile(filename string) bool {
	return strings.HasSuffix(strings.ToLower(filename), ".zip")
}

// writeStreamingZip writes the graph as streaming JSON inside a ZIP archive.
func writeStreamingZip(w io.Writer, sourceKind string, progress ProgressFunc,
	nodeFileName, edgeFileName string, nodeCount, edgeCount int) error {

	zw := zip.NewWriter(w)

	header := &zip.FileHeader{
		Name:   "graph.json",
		Method: zip.Deflate,
	}
	entryWriter, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}

	if err := writeStreamingJSON(entryWriter, sourceKind, progress, nodeFileName, edgeFileName, nodeCount, edgeCount); err != nil {
		return err
	}

	return zw.Close()
}
