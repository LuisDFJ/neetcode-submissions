func maximumProfit(profit []int, weight []int, capacity int) int {
	N,M := len(weight),capacity

	prev := make([]int, M+1)

	for c := range prev {
		if c >= weight[0] {
			prev[c] = profit[0]
		}
	}

	for i := 1 ; i < N; i++ {
		curr := make([]int, M+1)
		for c := 0; c <= M; c++ {
			maxProfit := prev[c]
			if c >= weight[i] {
				maxProfit = max(maxProfit, profit[i] + prev[c-weight[i]])
			}
			curr[c] = maxProfit
		}
		prev = curr
	}

	return prev[M]
}
