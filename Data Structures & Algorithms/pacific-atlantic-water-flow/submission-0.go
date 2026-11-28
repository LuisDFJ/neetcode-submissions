type Set map[[2]int]struct{}

func newSet() Set {
	return Set {}
}

func (s Set) add(p [2]int) {
	s[p] = struct{}{}
}

func (s Set) remove(p [2]int) {
	if s.isIn(p) {
		delete(s,p)
	}
}

func (s Set) isIn(p [2]int) bool {
	_, exists := s[p]
	return exists
}

func pacificAtlantic(heights [][]int) [][]int {
	N,M := len(heights), len(heights[0])

	var dfs func(i,j,h int, visited Set)
	dfs = func(i,j,h int, visited Set) {
		// Out of bounds detection
		if i < 0 || i == N || j < 0 || j == M {
			return
		}
		// Visited detection
		if visited.isIn([2]int{i,j}) {
			return
		}

		// Uphill detection
		curr_h := heights[i][j]
		if curr_h >= h {
			visited.add([2]int{i,j})
			for _, p := range [][2]int{ {i-1,j}, {i+1,j}, {i,j-1}, {i,j+1} } {
				dfs(p[0],p[1],curr_h,visited)
			}
		}
	}


	pacific_set := newSet()
	atlantic_set := newSet()

	// Horizontal Borders
	for j := range M {
		// Horizontal Pacific Borders
		dfs(0,j,0,pacific_set)
		// Horizontal Atlantic Borders
		dfs(N-1,j,0,atlantic_set)
	}

	// Vertical Borders
	for i := range N {
		// Vertical Pacific Borders
		dfs(i,0,0,pacific_set)
		// Vertical Atlantic Borders
		dfs(i,M-1,0,atlantic_set)
	}

	return merge(pacific_set,atlantic_set)
}

func merge(a Set, b Set) [][]int {
	res := [][]int{}
	for k := range a {
		if b.isIn(k) {
			// TODO: k is [2]int
			res = append(res,k[:])
		}
	}
	return res
}
