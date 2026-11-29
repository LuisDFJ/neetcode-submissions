type Set map[int]struct{}

func newSet() Set {
	return Set {}
}

func (s Set) add(n int) {
	s[n] = struct{}{}
}

func (s Set) remove(n int) {
	delete(s,n)
}

func (s Set) isIn(n int) bool {
	_,exists := s[n]
	return exists
}

func canFinish(numCourses int, prerequisites [][]int) bool {
	adj := make(map[int][]int)
	for _,p := range prerequisites {
		adj[p[0]] = append(adj[p[0]], p[1])
	}

	var dfs func(int,Set,Set) bool
	dfs = func(course int, stack Set, visited Set) bool {
		if stack.isIn(course) {
			return false
		}
		if visited.isIn(course) {
			return true
		}

		visited.add(course)
		stack.add(course)
		for _,n := range adj[course] {
			if !dfs(n,stack,visited) {
				return false
			}
		}
		stack.remove(course)
		return true
	}

	visited := newSet()
	stack := newSet()
	for course := range numCourses {
		if !dfs(course, stack, visited) {
			return false
		}
	}
	return true
}
