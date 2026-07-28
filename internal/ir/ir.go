package ir

import (
	"time"
)

type NodeID string

type NodeType int

const (
	NodeTypeFile NodeType = iota
	NodeTypePackage
	NodeTypeStruct
	NodeTypeInterface
	NodeTypeFunction
	NodeTypeMethod
	NodeTypeField
	NodeTypeImport
	NodeTypeDependency
)

type Node struct {
	ID         NodeID
	Type       NodeType
	Name       string
	FilePath   string
	ParentID   NodeID
	Metadata   map[string]interface{}
	CreatedAt  time.Time
}

type Edge struct {
	From       NodeID
	To         NodeID
	Type       EdgeType
	Metadata   map[string]interface{}
}

type EdgeType int

const (
	EdgeTypeContains EdgeType = iota
	EdgeTypeDependsOn
	EdgeTypeImplements
	EdgeTypeExtends
	EdgeTypeUses
)

type IR struct {
	Nodes []Node
	Edges []Edge
}

func NewIR() *IR {
	return &IR{
		Nodes: make([]Node, 0),
		Edges: make([]Edge, 0),
	}
}

func (ir *IR) AddNode(node Node) {
	ir.Nodes = append(ir.Nodes, node)
}

func (ir *IR) AddEdge(edge Edge) {
	ir.Edges = append(ir.Edges, edge)
}

func (ir *IR) GetNodeByID(id NodeID) *Node {
	for i := range ir.Nodes {
		if ir.Nodes[i].ID == id {
			return &ir.Nodes[i]
		}
	}
	return nil
}

func (ir *IR) GetNodesByType(nodeType NodeType) []Node {
	var nodes []Node
	for _, node := range ir.Nodes {
		if node.Type == nodeType {
			nodes = append(nodes, node)
		}
	}
	return nodes
}

func (ir *IR) GetEdgesFrom(nodeID NodeID) []Edge {
	var edges []Edge
	for _, edge := range ir.Edges {
		if edge.From == nodeID {
			edges = append(edges, edge)
		}
	}
	return edges
}

func (ir *IR) GetEdgesTo(nodeID NodeID) []Edge {
	var edges []Edge
	for _, edge := range ir.Edges {
		if edge.To == nodeID {
			edges = append(edges, edge)
		}
	}
	return edges
}
