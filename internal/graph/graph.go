package graph

import (
	"sync"
	"time"
)

type NodeID string

type NodeType int

const (
	NodeTypeModule NodeType = iota
	NodeTypePackage
	NodeTypeFile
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
	From     NodeID
	To       NodeID
	Type     EdgeType
	Metadata map[string]interface{}
}

type EdgeType int

const (
	EdgeTypeContains EdgeType = iota
	EdgeTypeDependsOn
	EdgeTypeImplements
	EdgeTypeExtends
	EdgeTypeUses
)

type Graph struct {
	mu    sync.RWMutex
	nodes map[NodeID]*Node
	edges map[NodeID][]Edge
}

func NewGraph() *Graph {
	return &Graph{
		nodes: make(map[NodeID]*Node),
		edges: make(map[NodeID][]Edge),
	}
}

func (g *Graph) AddNode(node Node) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.nodes[node.ID] = &node
}

func (g *Graph) AddEdge(edge Edge) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.edges[edge.From] = append(g.edges[edge.From], edge)
}

func (g *Graph) GetNode(id NodeID) *Node {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.nodes[id]
}

func (g *Graph) GetEdgesFrom(id NodeID) []Edge {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.edges[id]
}

func (g *Graph) GetNodesByType(nodeType NodeType) []Node {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var nodes []Node
	for _, node := range g.nodes {
		if node.Type == nodeType {
			nodes = append(nodes, *node)
		}
	}
	return nodes
}

func (g *Graph) GetDependencies(id NodeID) []NodeID {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var deps []NodeID
	for _, edge := range g.edges[id] {
		if edge.Type == EdgeTypeDependsOn {
			deps = append(deps, edge.To)
		}
	}
	return deps
}

func (g *Graph) GetDependents(id NodeID) []NodeID {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var dependents []NodeID
	for from, edges := range g.edges {
		for _, edge := range edges {
			if edge.To == id && edge.Type == EdgeTypeDependsOn {
				dependents = append(dependents, from)
			}
		}
	}
	return dependents
}

func (g *Graph) HasCircularDependency() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()

	visited := make(map[NodeID]bool)
	recStack := make(map[NodeID]bool)

	for id := range g.nodes {
		if !visited[id] {
			if g.dfs(id, visited, recStack) {
				return true
			}
		}
	}
	return false
}

func (g *Graph) dfs(nodeID NodeID, visited, recStack map[NodeID]bool) bool {
	visited[nodeID] = true
	recStack[nodeID] = true

	for _, edge := range g.edges[nodeID] {
		if edge.Type == EdgeTypeDependsOn {
			if !visited[edge.To] {
				if g.dfs(edge.To, visited, recStack) {
					return true
				}
			} else if recStack[edge.To] {
				return true
			}
		}
	}

	recStack[nodeID] = false
	return false
}

func (g *Graph) TopologicalSort() ([]NodeID, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if g.hasCycle() {
		return nil, ErrCircularDependency
	}

	inDegree := make(map[NodeID]int)
	for id := range g.nodes {
		inDegree[id] = 0
	}

	for _, edges := range g.edges {
		for _, edge := range edges {
			if edge.Type == EdgeTypeDependsOn {
				inDegree[edge.To]++
			}
		}
	}

	var queue []NodeID
	for id, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, id)
		}
	}

	var sorted []NodeID
	for len(queue) > 0 {
		nodeID := queue[0]
		queue = queue[1:]
		sorted = append(sorted, nodeID)

		for _, edge := range g.edges[nodeID] {
			if edge.Type == EdgeTypeDependsOn {
				inDegree[edge.To]--
				if inDegree[edge.To] == 0 {
					queue = append(queue, edge.To)
				}
			}
		}
	}

	return sorted, nil
}

func (g *Graph) hasCycle() bool {
	visited := make(map[NodeID]bool)
	recStack := make(map[NodeID]bool)

	for id := range g.nodes {
		if !visited[id] {
			if g.dfs(id, visited, recStack) {
				return true
			}
		}
	}
	return false
}

var ErrCircularDependency = &GraphError{Code: "GRAPH-001", Message: "circular dependency detected"}

type GraphError struct {
	Code    string
	Message string
}

func (e *GraphError) Error() string {
	return e.Code + ": " + e.Message
}
