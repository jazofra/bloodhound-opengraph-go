# bloodhound-opengraph-go

A Go library for building [BloodHound OpenGraph](https://bloodhound.specterops.io/opengraph) data. It provides the core types, graph builders, export utilities, schema validation, and a BloodHound API client needed to create OpenGraph extensions.

## Why This Library Exists

Several Go-based BloodHound collector tools independently implement the same OpenGraph structures, JSON serialization, graph building, and export logic:

- [**ShareHound**](https://github.com/jazofra/sharehound) - Network share enumeration
- [**CyberArkHound**](https://github.com/jazofra/cyberarkhound) - CyberArk privilege analysis
- [**vCenterHoundGo**](https://github.com/jazofra/vcenterhoundgo) - VMware vCenter infrastructure mapping
- [**MSSQLHound**](https://github.com/jazofra/mssqlhound) - MSSQL privilege graph

This library consolidates those common patterns into a single, tested module so collector authors can focus on their domain logic instead of reimplementing OpenGraph plumbing.

## Installation

```bash
go get github.com/jazofra/bloodhound-opengraph-go
```

```go
import opengraph "github.com/jazofra/bloodhound-opengraph-go"
```

**Requirements:** Go 1.21+, zero external dependencies.

## Quick Start

```go
package main

import (
    "log"
    opengraph "github.com/jazofra/bloodhound-opengraph-go"
)

func main() {
    // Build a graph
    b := opengraph.NewBuilder("MyCollector")

    b.AddNode(opengraph.NewNode("server-1", "MyCollector_Server").
        SetProperty("name", "db-prod-01").
        SetProperty("hostname", "db-prod-01.corp.local"))

    b.AddNode(opengraph.NewNode("user-1", "MyCollector_User").
        SetProperty("name", "svc-account"))

    b.AddEdge(opengraph.NewEdge("user-1", "server-1", "MyCollector_AdminTo"))

    // Export to JSON (or .zip)
    if err := b.ExportToFile("output.json"); err != nil {
        log.Fatal(err)
    }
    // Produces: { "metadata": {"source_kind": "MyCollector"}, "graph": {"nodes": [...], "edges": [...]}}
}
```

## Core Concepts

The BloodHound [OpenGraph schema](https://bloodhound.specterops.io/opengraph/schema) defines the JSON format:

```json
{
  "metadata": { "source_kind": "MyCollector" },
  "graph": {
    "nodes": [
      { "id": "unique-id", "kinds": ["MyCollector_Server"], "properties": { "name": "srv01" } }
    ],
    "edges": [
      { "start": { "value": "user-1" }, "end": { "value": "server-1" }, "kind": "MyCollector_AdminTo" }
    ]
  }
}
```

Key rules:
- **Nodes** have an `id`, up to 3 `kinds`, and a `properties` map (primitives or homogeneous arrays of primitives only).
- **Edges** connect two endpoints via a `kind`. Endpoints can match by `id` (default), `name`, or `property`.
- **Kind names** must match `^[A-Za-z0-9_]+$` (no dashes, no spaces).
- Property keys must be **lowercase**. The name `objectid` is **reserved**.

## Usage Guide

### Nodes

```go
// Create a node with one or more kinds
node := opengraph.NewNode("unique-id", "MyCollector_Server", "MyCollector_Base")

// Set properties (fluent API)
node.SetProperty("name", "db-prod-01").
    SetProperty("hostname", "db-prod-01.corp.local").
    SetProperty("port", 1433).
    SetProperty("tags", []interface{}{"production", "database"})

// Read properties
name := node.GetStringProperty("name")          // "db-prod-01"
val, ok := node.GetProperty("port")             // 1433, true
```

### Edges

```go
// Match by ID (default)
edge := opengraph.NewEdge("user-1", "server-1", "MyCollector_AdminTo")

// Match by name (resolves against node "name" property)
edge := opengraph.NewEdgeByName("DOMAIN\\admin", "SERVER01", "MyCollector_HasSession")

// Match by property with kind filter
edge := opengraph.NewEdgeByProperty(
    "S-1-5-21-...", "User",    // start: match objectid on User nodes
    "S-1-5-21-...", "Group",   // end: match objectid on Group nodes
    "MemberOf",
)

// Set edge properties
edge.SetProperty("permissions", "read,write")

// Fine-grained endpoint control
edge.SetStartMatchBy("property").SetStartKind("MyCollector_User")
edge.SetEndMatchBy("id").SetEndKind("MyCollector_Server")
```

### In-Memory Builder

Best for small-to-medium graphs that fit in memory. Thread-safe. Deduplicates nodes by ID (merging properties) and edges by `(start, end, kind)`.

```go
b := opengraph.NewBuilder("MyCollector")

// Nodes are deduplicated - second call merges properties
b.AddNode(opengraph.NewNode("n1", "Type").SetProperty("name", "first"))
b.AddNode(opengraph.NewNode("n1", "Type").SetProperty("extra", "value"))
// Result: node "n1" has both "name" and "extra" properties

// Shorthand for add-or-update
b.EnsureNode("n2", []string{"Type"}, map[string]interface{}{"name": "test"})

// Edges are deduplicated by (start, end, kind)
b.AddEdge(opengraph.NewEdge("n1", "n2", "Related"))
b.AddEdge(opengraph.NewEdge("n1", "n2", "Related"))  // silently ignored

// Lookup
node, ok := b.GetNode("n1")
fmt.Println(b.NodeCount(), b.EdgeCount())

// Export
payload := b.Payload()                    // get as *Payload
b.ExportToFile("output.json")             // write to file
b.ExportToFile("output.zip")              // or ZIP
```

### Streaming Writer

Best for large datasets where you want to write directly to a file without holding everything in memory. Nodes must be written before edges.

```go
w, err := opengraph.NewStreamingWriter("output.json", "MyCollector")
if err != nil {
    log.Fatal(err)
}

// Write all nodes first
w.WriteNode(opengraph.NewNode("n1", "Type").SetProperty("name", "Node1"))
w.WriteNode(opengraph.NewNode("n2", "Type"))

// Then write edges (duplicate edges are automatically skipped)
w.WriteEdge(opengraph.NewEdge("n1", "n2", "Related"))

// Finalize
if err := w.Close(); err != nil {
    log.Fatal(err)
}

nodes, edges := w.Stats()
fmt.Printf("Wrote %d nodes, %d edges to %s\n", nodes, edges, w.FilePath())
```

### Disk-Backed Graph

Best for very large graphs where even node objects don't fit in memory. Stores data in temporary NDJSON files; only node IDs are kept in memory for deduplication. Supports streaming export with progress callbacks.

```go
g, err := opengraph.NewDiskGraph("MyCollector")
if err != nil {
    log.Fatal(err)
}
defer g.Close()  // removes temp files

// Add nodes and edges in any order
g.AddNode(opengraph.NewNode("n1", "Type").SetProperty("name", "Node1"))
g.AddEdge(opengraph.NewEdge("n1", "n2", "Related"))

// Node lookup (linear scan of temp file - use sparingly)
node, ok := g.GetNode("n1")

// Export with progress reporting
g.ExportToFileWithProgress("output.zip", func(phase string, current, total int) {
    fmt.Printf("%s: %d/%d\n", phase, current, total)
})

// Or get as in-memory JSON (loads everything)
data, err := g.ToJSON()
```

### Export / Import

```go
// Write a Payload to file (auto-detects .json or .zip by extension)
opengraph.ExportToFile("graph.json", payload)
opengraph.ExportToFile("graph.zip", payload)

// Write to specific formats
opengraph.WriteJSONFile("graph.json", payload)
opengraph.WriteZipFile("graph.zip", payload)

// Write to any io.Writer
opengraph.WriteJSON(os.Stdout, payload)

// Read back
payload, err := opengraph.ReadFromFile("graph.json")   // or .zip
payload, err := opengraph.ReadFrom(reader)              // from io.Reader
```

### Validation

Validate nodes, edges, and properties against the [OpenGraph schema](https://bloodhound.specterops.io/opengraph/schema) rules:

```go
node := opengraph.NewNode("n1", "Valid_Type")
if err := opengraph.ValidateNode(node); err != nil {
    log.Fatal(err)
}

edge := opengraph.NewEdge("n1", "n2", "Valid_Edge")
if err := opengraph.ValidateEdge(edge); err != nil {
    log.Fatal(err)
}

// Property-level validation
props := map[string]interface{}{"name": "test", "count": 42}
if err := opengraph.ValidateProperties(props); err != nil {
    log.Fatal(err)
}
```

What gets validated:
| Rule | Detail |
|---|---|
| Node ID required | `id` must not be empty |
| Max 3 kinds | `kinds` array limited to 3 elements |
| Kind format | Must match `^[A-Za-z0-9_]+$` |
| Property keys lowercase | `"Name"` is rejected, `"name"` is accepted |
| Reserved property | `"objectid"` cannot be used |
| Primitive values only | No nested objects; arrays must be homogeneous |

### BloodHound API Client

Authenticated client for the BloodHound API using HMAC-SHA256 request signing:

```go
client := opengraph.NewClient(
    "https://bloodhound.corp.local",
    "your-key-id",
    "your-key-secret",
)

// Query domain information
domainMap, err := client.GetDomainMap()  // map[NetBIOS]FQDN
computerMap, err := client.GetComputerMap([]string{"CORP.LOCAL"})  // map[hostname]objectid

// Upload graph data directly
client.UploadGraph(payload)              // upload a *Payload
client.UploadFile("output.zip")          // upload a file

// Use for custom API calls (request is automatically signed)
req, _ := http.NewRequest("GET", "https://bloodhound.corp.local/api/v2/...", nil)
resp, err := client.Do(req)
```

### Model & Icon Definitions

Define custom node/edge kinds and their icons for the BloodHound UI:

```go
model := &opengraph.ModelDefinition{
    NodeKinds: []opengraph.NodeKindDefinition{
        {Kind: "MyCollector_Server", Icon: &opengraph.Icon{
            Type: "font-awesome", Name: "server", Color: "#42b9f5",
        }},
        {Kind: "MyCollector_Database", Icon: &opengraph.Icon{
            Type: "font-awesome", Name: "database", Color: "#f54242",
        }},
    },
    EdgeKinds: []opengraph.EdgeKindDefinition{
        {Kind: "MyCollector_AdminTo"},
        {Kind: "MyCollector_Contains"},
    },
}

model.WriteModelFile("model.json")   // {"node_kinds": [...], "edge_kinds": [...]}
model.WriteIconFile("icons.json")    // {"MyCollector_Server": {"type": "font-awesome", ...}}
```

## Choosing a Graph Strategy

| | **Builder** | **StreamingWriter** | **DiskGraph** |
|---|---|---|---|
| **Memory** | All in memory | Edges dedup in memory | Only node IDs in memory |
| **Scale** | Small-medium | Large | Very large |
| **Node dedup** | By ID (merge) | None (caller manages) | By ID (skip) |
| **Edge dedup** | By start+end+kind | By full JSON content | None (caller manages) |
| **Add order** | Any order | Nodes first, then edges | Any order |
| **Export** | `.json` or `.zip` | `.json` only | `.json` or `.zip` |
| **Thread-safe** | Yes | Yes | Yes |
| **Use when** | Graph fits in memory, need lookups | Write-once sequential flow | Millions of nodes, memory constrained |
| **Based on** | vCenterHoundGo, CyberArkHound | MSSQLHound | ShareHound |

## Schema Reference

For the full specification, see:
- [OpenGraph Schema](https://bloodhound.specterops.io/opengraph/schema)
- [Developer Best Practices](https://bloodhound.specterops.io/opengraph/developer/best-practices)

Best practices for extensions:
- Include a **model file** defining your custom node and edge kinds
- Include an **icon pack** for custom node types
- Provide **documentation** for each node/edge kind (abuse vectors, remediation, OPSEC)
- Support **API integration** for direct uploads to BloodHound
- Provide a **Cypher query starter pack** for common attack path queries

## Consumer Projects

This library is used by:

| Project | Domain | Repository |
|---|---|---|
| ShareHound | Network share enumeration | [jazofra/sharehound](https://github.com/jazofra/sharehound) |
| CyberArkHound | CyberArk PAM privilege analysis | [jazofra/cyberarkhound](https://github.com/jazofra/cyberarkhound) |
| vCenterHoundGo | VMware vCenter infrastructure | [jazofra/vcenterhoundgo](https://github.com/jazofra/vcenterhoundgo) |
| MSSQLHound | MSSQL privilege graph | [jazofra/mssqlhound](https://github.com/jazofra/mssqlhound) |

## License

See [LICENSE](LICENSE) for details.
