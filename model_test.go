package opengraph

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteModelFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "model.json")

	m := &ModelDefinition{
		NodeKinds: []NodeKindDefinition{
			{Kind: "MSSQL_Server", Icon: &Icon{Type: "font-awesome", Name: "server", Color: "#42b9f5"}},
			{Kind: "MSSQL_Database"},
		},
		EdgeKinds: []EdgeKindDefinition{
			{Kind: "MSSQL_MemberOf"},
			{Kind: "MSSQL_Contains"},
		},
	}

	if err := m.WriteModelFile(filePath); err != nil {
		t.Fatalf("WriteModelFile: %v", err)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	var parsed struct {
		NodeKinds []string `json:"node_kinds"`
		EdgeKinds []string `json:"edge_kinds"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(parsed.NodeKinds) != 2 || parsed.NodeKinds[0] != "MSSQL_Server" {
		t.Errorf("unexpected node_kinds: %v", parsed.NodeKinds)
	}
	if len(parsed.EdgeKinds) != 2 || parsed.EdgeKinds[0] != "MSSQL_MemberOf" {
		t.Errorf("unexpected edge_kinds: %v", parsed.EdgeKinds)
	}
}

func TestWriteIconFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "icons.json")

	m := &ModelDefinition{
		NodeKinds: []NodeKindDefinition{
			{Kind: "Server", Icon: &Icon{Type: "font-awesome", Name: "server", Color: "#42b9f5"}},
			{Kind: "Database"}, // no icon
		},
	}

	if err := m.WriteIconFile(filePath); err != nil {
		t.Fatalf("WriteIconFile: %v", err)
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	var parsed map[string]*Icon
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(parsed) != 1 {
		t.Errorf("expected 1 icon (no-icon kinds excluded), got %d", len(parsed))
	}
	icon := parsed["Server"]
	if icon == nil || icon.Name != "server" || icon.Color != "#42b9f5" {
		t.Errorf("unexpected icon: %+v", icon)
	}
}
