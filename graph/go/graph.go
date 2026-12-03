// Package graph provides adjacency-list unweighted graph data structures.
//
// Not thread-safe: Graph has no synchronization; concurrent use requires the caller to add its own locking.
package graph

// Graph is an adjacency-list unweighted graph with string vertices, supporting directed/undirected modes.
type Graph struct {
	adj      map[string][]string
	directed bool
	edges    int
}

func NewGraph(directed bool) *Graph {
	return &Graph{
		adj:      make(map[string][]string),
		directed: directed,
	}
}

// AddVertex adds a vertex; it is a no-op if the vertex already exists.
func (this *Graph) AddVertex(v string) {
	if _, ok := this.adj[v]; !ok {
		this.adj[v] = nil
	}
}

// AddEdge adds an edge, auto-creating missing endpoint vertices; a duplicate edge is a no-op.
func (this *Graph) AddEdge(from, to string) {
	if this.hasEdge(from, to) {
		return
	}
	this.AddVertex(from)
	this.AddVertex(to)
	this.adj[from] = append(this.adj[from], to)
	this.edges++
	// For an undirected self-loop (from==to), appending the reverse entry would write the same adjacency list twice; add the reverse edge only when the two endpoints differ.
	if !this.directed && from != to {
		this.adj[to] = append(this.adj[to], from)
	}
}

func (this *Graph) hasEdge(from, to string) bool {
	for _, v := range this.adj[from] {
		if v == to {
			return true
		}
	}
	return false
}

func (this *Graph) VertexCount() int {
	return len(this.adj)
}

func (this *Graph) EdgeCount() int {
	return this.edges
}

func (this *Graph) Neighbors(v string) []string {
	out := make([]string, len(this.adj[v]))
	copy(out, this.adj[v])
	return out
}

// HasEdge reports whether an edge exists.
func (this *Graph) HasEdge(from, to string) bool {
	return this.hasEdge(from, to)
}

// BFS performs a breadth-first traversal and returns the visit order reachable from start.
func (this *Graph) BFS(start string) []string {
	if _, ok := this.adj[start]; !ok {
		return nil
	}
	visited := map[string]bool{start: true}
	queue := []string{start}
	out := make([]string, 0, len(this.adj))
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		out = append(out, cur)
		for _, next := range this.adj[cur] {
			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}
	return out
}

// DFS performs a depth-first traversal (pre-order) and returns the visit order reachable from start.
func (this *Graph) DFS(start string) []string {
	if _, ok := this.adj[start]; !ok {
		return nil
	}
	visited := make(map[string]bool)
	out := make([]string, 0, len(this.adj))
	var visit func(v string)
	visit = func(v string) {
		visited[v] = true
		out = append(out, v)
		for _, next := range this.adj[v] {
			if !visited[next] {
				visit(next)
			}
		}
	}
	visit(start)
	return out
}

// ShortestPath returns the shortest path from from to to (edge weight 1), including both endpoints; it returns a single vertex when from equals to, and nil when unreachable or a vertex is absent.
func (this *Graph) ShortestPath(from, to string) []string {
	if _, ok := this.adj[from]; !ok {
		return nil
	}
	if _, ok := this.adj[to]; !ok {
		return nil
	}
	if from == to {
		return []string{from}
	}
	// BFS records parents; trace the path back on the first hit of to.
	parent := map[string]string{from: ""}
	queue := []string{from}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		for _, next := range this.adj[cur] {
			if _, seen := parent[next]; seen {
				continue
			}
			parent[next] = cur
			if next == to {
				path := []string{to}
				for p := cur; p != ""; p = parent[p] {
					path = append(path, p)
				}
				// Path is currently to...from; reverse it in place.
				for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
					path[i], path[j] = path[j], path[i]
				}
				return path
			}
			queue = append(queue, next)
		}
	}
	return nil
}
