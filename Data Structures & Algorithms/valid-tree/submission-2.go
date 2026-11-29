type Status int
const (
	UNVISITED Status = 0
	VISITING Status = 1
	VISITED Status = 2
)

func hasCycle(node int, parent int, adj [][]int, status []Status) bool {
	if status[node] == VISITED {
		return false
	}
	if status[node] == VISITING {
		return true
	}

	status[node] = VISITING
	for _,neighbor := range adj[node] {
		if neighbor != parent && hasCycle(neighbor,node,adj,status) {
			return true
		}
	}
	status[node] = VISITED
	return false
}

func validTree(n int, edges [][]int) bool {
	if len(edges) != n-1 { return false }

	adj := make([][]int, n)
	for _, edge := range edges {
		u,v := edge[0], edge[1]
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	status := make([]Status, n)
	return !hasCycle(0,-1,adj,status) && check_status(status, VISITED)
}

func check_status(status []Status, ref Status) bool {
	for _,s := range status {
		if s != ref {
			return false
		}
	}
	return true
}
