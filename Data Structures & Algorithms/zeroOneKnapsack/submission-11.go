func maximumProfit(profit []int, weight []int, capacity int) int {
	N,M := len(weight),capacity
	dp := make([][]int, N)
	for i := range N {
		dp[i] = make([]int, M+1)
	}

	for c := range M+1 {
		if c >= weight[0] {
			dp[0][c] = profit[0]
		}
	}

	for i := 1 ; i < N; i++ {
		for c := 0; c <= M; c++ {
			maxProfit := dp[i-1][c]
			if c >= weight[i] {
				maxProfit = max(maxProfit, profit[i] + dp[i-1][c-weight[i]])
			}
			dp[i][c] = maxProfit
		}
	}

	return dp[N-1][M]
}
