package ir

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewIR(t *testing.T) {
	ir := NewIR()
	assert.NotNil(t, ir)
	assert.Empty(t, ir.Nodes)
	assert.Empty(t, ir.Edges)
}

func TestAddNode(t *testing.T) {
	ir := NewIR()

	node := Node{
		ID:       "node-1",
		Type:     NodeTypeFile,
		Name:     "main.go",
		FilePath: "/path/to/main.go",
	}

	ir.AddNode(node)
	assert.Len(t, ir.Nodes, 1)
	assert.Equal(t, "node-1", string(ir.Nodes[0].ID))
}

func TestAddEdge(t *testing.T) {
	ir := NewIR()

	edge := Edge{
		From: "node-1",
		To:   "node-2",
		Type: EdgeTypeDependsOn,
	}

	ir.AddEdge(edge)
	assert.Len(t, ir.Edges, 1)
}

func TestGetNodeByID(t *testing.T) {
	ir := NewIR()

	node := Node{
		ID:   "node-1",
		Type: NodeTypeFile,
		Name: "main.go",
	}

	ir.AddNode(node)

	found := ir.GetNodeByID("node-1")
	assert.NotNil(t, found)
	assert.Equal(t, "main.go", found.Name)

	notFound := ir.GetNodeByID("node-999")
	assert.Nil(t, notFound)
}

func TestGetNodesByType(t *testing.T) {
	ir := NewIR()

	ir.AddNode(Node{ID: "node-1", Type: NodeTypeFile, Name: "file1.go"})
	ir.AddNode(Node{ID: "node-2", Type: NodeTypePackage, Name: "pkg1"})
	ir.AddNode(Node{ID: "node-3", Type: NodeTypeFile, Name: "file2.go"})

	files := ir.GetNodesByType(NodeTypeFile)
	assert.Len(t, files, 2)
}
