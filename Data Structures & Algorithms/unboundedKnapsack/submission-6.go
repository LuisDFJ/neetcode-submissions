func maximumProfit(profit []int, weight []int, capacity int) int {
	N,M := len(profit), capacity

	prev := make([]int,M+1)
	for c := range prev {
		if c >= weight[0] {
			prev[c] = (c/weight[0]) * profit[0]
		}
	}

	for i := 1 ; i < N ; i++ {
		curr := make([]int, M+1)
		for c := 1 ; c <= M ; c++ {
			val := prev[c]
			if c >= weight[i] {
				val = max(val, profit[i] + curr[c - weight[i]])
			}
			curr[c] = val
		}
		prev = curr
	}
	return prev[M]
}
