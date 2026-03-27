package opengraph

import (
	"encoding/json"
	"os"
)

// Icon represents a node icon definition for BloodHound.
type Icon struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

// NodeKindDefinition defines a custom node kind with an optional icon.
type NodeKindDefinition struct {
	Kind string
	Icon *Icon
}

// EdgeKindDefinition defines a custom edge kind.
type EdgeKindDefinition struct {
	Kind string
}

// ModelDefinition describes custom node and edge kinds for a BloodHound
// OpenGraph extension.
type ModelDefinition struct {
	NodeKinds []NodeKindDefinition
	EdgeKinds []EdgeKindDefinition
}

// WriteModelFile writes the model definition to a JSON file.
// The output format matches what BloodHound expects for custom type definitions.
func (m *ModelDefinition) WriteModelFile(filename string) error {
	type modelOutput struct {
		NodeKinds []string `json:"node_kinds"`
		EdgeKinds []string `json:"edge_kinds"`
	}

	out := modelOutput{
		NodeKinds: make([]string, 0, len(m.NodeKinds)),
		EdgeKinds: make([]string, 0, len(m.EdgeKinds)),
	}
	for _, nk := range m.NodeKinds {
		out.NodeKinds = append(out.NodeKinds, nk.Kind)
	}
	for _, ek := range m.EdgeKinds {
		out.EdgeKinds = append(out.EdgeKinds, ek.Kind)
	}

	return writeJSONToFile(filename, out)
}

// WriteIconFile writes the icon definitions to a JSON file.
// Only node kinds with a non-nil Icon are included.
func (m *ModelDefinition) WriteIconFile(filename string) error {
	icons := make(map[string]*Icon)
	for _, nk := range m.NodeKinds {
		if nk.Icon != nil {
			icons[nk.Kind] = nk.Icon
		}
	}
	return writeJSONToFile(filename, icons)
}

func writeJSONToFile(filename string, v interface{}) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
