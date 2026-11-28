func sink(i,j,N,M int, grid [][]byte) {
	// If i,j are out of bounds return
	if !(i >= 0 && i < N && j >= 0 && j < M) {
		return
	}
	if grid[i][j] == '0' {
		return
	}

	// Mark as visited
	grid[i][j] = '0'

	sink(i+1,j,N,M,grid)
	sink(i-1,j,N,M,grid)
	sink(i,j+1,N,M,grid)
	sink(i,j-1,N,M,grid)
}

func numIslands(grid [][]byte) int {
	N,M := len(grid), len(grid[0])
    
	count := 0
	for i := range N {
		for j := range M {
			if grid[i][j] == '1' {
				count ++
				sink(i,j,N,M,grid)
			}
		}
	}
	return count
}
