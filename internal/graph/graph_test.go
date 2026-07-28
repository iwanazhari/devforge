package graph

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewGraph(t *testing.T) {
	g := NewGraph()
	assert.NotNil(t, g)
	assert.Empty(t, g.nodes)
	assert.Empty(t, g.edges)
}

func TestAddNode(t *testing.T) {
	g := NewGraph()

	node := Node{
		ID:       "node-1",
		Type:     NodeTypeModule,
		Name:     "main",
		FilePath: "/path/to/main",
	}

	g.AddNode(node)
	assert.Len(t, g.nodes, 1)
}

func TestAddEdge(t *testing.T) {
	g := NewGraph()

	g.AddNode(Node{ID: "node-1", Type: NodeTypeModule, Name: "main"})
	g.AddNode(Node{ID: "node-2", Type: NodeTypePackage, Name: "pkg"})

	edge := Edge{
		From: "node-1",
		To:   "node-2",
		Type: EdgeTypeContains,
	}

	g.AddEdge(edge)
	assert.Len(t, g.edges["node-1"], 1)
}

func TestGetDependencies(t *testing.T) {
	g := NewGraph()

	g.AddNode(Node{ID: "node-1", Type: NodeTypeModule, Name: "main"})
	g.AddNode(Node{ID: "node-2", Type: NodeTypePackage, Name: "pkg"})

	g.AddEdge(Edge{From: "node-1", To: "node-2", Type: EdgeTypeDependsOn})

	deps := g.GetDependencies("node-1")
	assert.Len(t, deps, 1)
	assert.Equal(t, NodeID("node-2"), deps[0])
}

func TestHasCircularDependency(t *testing.T) {
	g := NewGraph()

	g.AddNode(Node{ID: "node-1", Type: NodeTypeModule, Name: "main"})
	g.AddNode(Node{ID: "node-2", Type: NodeTypePackage, Name: "pkg"})

	g.AddEdge(Edge{From: "node-1", To: "node-2", Type: EdgeTypeDependsOn})
	g.AddEdge(Edge{From: "node-2", To: "node-1", Type: EdgeTypeDependsOn})

	assert.True(t, g.HasCircularDependency())
}

func TestTopologicalSort(t *testing.T) {
	g := NewGraph()

	g.AddNode(Node{ID: "node-1", Type: NodeTypeModule, Name: "main"})
	g.AddNode(Node{ID: "node-2", Type: NodeTypePackage, Name: "pkg"})
	g.AddNode(Node{ID: "node-3", Type: NodeTypePackage, Name: "util"})

	g.AddEdge(Edge{From: "node-1", To: "node-2", Type: EdgeTypeDependsOn})
	g.AddEdge(Edge{From: "node-2", To: "node-3", Type: EdgeTypeDependsOn})

	sorted, err := g.TopologicalSort()
	assert.NoError(t, err)
	assert.Len(t, sorted, 3)
}
