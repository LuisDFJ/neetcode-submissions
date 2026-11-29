type Status int

const (
	UNVISITED Status = 0
	VISITING Status = 1
	VISITED Status = 2
)

func hasCycle(course int, adj [][]int, status []Status) bool {
	if status[course] == VISITED {
		return false
	}
	if status[course] == VISITING {
		return true
	}

	status[course] = VISITING
	for _,neighbor := range adj[course] {
		if hasCycle(neighbor, adj, status) {
			return true
		}
	}
	status[course] = VISITED
	return false
}

func canFinish(numCourses int, prerequisites [][]int) bool {
	adj := make([][]int, numCourses)
	for _,req := range prerequisites {
		u,v := req[0], req[1]
		adj[u] = append(adj[u], v)
	}

	status := make([]Status, numCourses)
	for course := range numCourses {
		if hasCycle(course, adj, status) {
			return false
		}
	}
	return true
}
