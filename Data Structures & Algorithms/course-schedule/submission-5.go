type Set map[int]struct{}

func newSet() Set {
	return Set{}
}

func (s Set) add(node int) {
	s[node] = struct{}{}
}

func (s Set) remove(node int) {
	if s.isIn(node) {
		delete(s,node)
	}
}

func (s Set) isIn(node int) bool {
	_,exists := s[node]
	return exists
}

func canFinish(numCourses int, prerequisites [][]int) bool {
	adj := make(map[int][]int)

	for _,req := range prerequisites {
		adj[req[0]] = append(adj[req[0]], req[1])
	}

	visited := newSet()
	
	var dfs func(node int) bool
	dfs = func(node int) bool {
		if visited.isIn(node) {
			return false
		}
		if _,exists := adj[node]; !exists {
			return true
		}

		visited.add(node)
		for _,neigh := range adj[node] {
			if !dfs(neigh) {
				return false
			}
		}
		visited.remove(node)
		adj[node] = []int{}

		return true
	}

	for course := range numCourses {
		if !dfs(course) {return false}
	}
	return true
}
