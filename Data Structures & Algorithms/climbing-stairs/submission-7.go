func dfs(i,n int, mem []int) int {
	if i > n {
		return 0
	}
	if i == n {
		return 1
	}
	if mem[i] != -1 {
		return mem[i]
	}

	res := dfs(i+1,n,mem) + dfs(i+2,n,mem)
	mem[i] = res
	return res
}

func climbStairs(n int) int {
	mem := make([]int, n+1)
	for i := range n+1 {
		mem[i] = -1
	}
	return dfs(0,n,mem)
}
