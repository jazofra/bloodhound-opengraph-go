// Package opengraph provides types and utilities for building BloodHound
// OpenGraph data.  It consolidates the common patterns used by collector
// tools (ShareHound, CyberArkHound, vCenterHoundGo, MSSQLHound) into a
// single reusable library.
//
// Import path:
//
//	import opengraph "github.com/jazofra/bloodhound-opengraph-go"
package opengraph

import (
	"encoding/json"
)

// Node represents a node in the BloodHound OpenGraph.
//
// Per the schema:
//   - id (string) is a unique identifier.
//   - kinds ([]string) are node type labels; first element determines the UI icon.
//     Maximum 3 kinds per node.
//   - properties may only contain primitives or homogeneous arrays of primitives.
type Node struct {
	ID         string                 `json:"id"`
	Kinds      []string               `json:"kinds"`
	Properties map[string]interface{} `json:"properties,omitempty"`
}

// NewNode creates a new Node with the given ID and kinds.
func NewNode(id string, kinds ...string) *Node {
	return &Node{
		ID:    id,
		Kinds: kinds,
	}
}

// SetProperty sets a property on the node. Returns the node for chaining.
func (n *Node) SetProperty(key string, value interface{}) *Node {
	if n.Properties == nil {
		n.Properties = make(map[string]interface{})
	}
	n.Properties[key] = value
	return n
}

// GetProperty returns a property value and whether it exists.
func (n *Node) GetProperty(key string) (interface{}, bool) {
	if n.Properties == nil {
		return nil, false
	}
	val, ok := n.Properties[key]
	return val, ok
}

// GetStringProperty returns a string property or "" if not found or not a string.
func (n *Node) GetStringProperty(key string) string {
	val, ok := n.GetProperty(key)
	if !ok {
		return ""
	}
	if s, ok := val.(string); ok {
		return s
	}
	return ""
}

// MarshalJSON implements custom JSON marshaling for Node.
func (n *Node) MarshalJSON() ([]byte, error) {
	m := make(map[string]interface{})
	m["id"] = n.ID

	if len(n.Kinds) > 0 {
		m["kinds"] = n.Kinds
	}

	if len(n.Properties) > 0 {
		m["properties"] = n.Properties
	}

	return json.Marshal(m)
}

// UnmarshalJSON implements custom JSON unmarshaling for Node.
// Supports both "kinds" (schema) and legacy "kind" (string) formats.
func (n *Node) UnmarshalJSON(data []byte) error {
	var raw struct {
		ID         string                 `json:"id"`
		Kind       interface{}            `json:"kind"`
		Kinds      interface{}            `json:"kinds"`
		Properties map[string]interface{} `json:"properties"`
	}

	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	n.ID = raw.ID
	n.Properties = raw.Properties

	// Prefer "kinds" (schema), fall back to "kind" (legacy)
	kindData := raw.Kinds
	if kindData == nil {
		kindData = raw.Kind
	}

	switch v := kindData.(type) {
	case string:
		n.Kinds = []string{v}
	case []interface{}:
		n.Kinds = make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				n.Kinds = append(n.Kinds, s)
			}
		}
	}

	return nil
}
