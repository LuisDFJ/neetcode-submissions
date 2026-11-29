func dfs(i int, c int, weight []int, profit []int, mem map[[2]int]int) int {
	if res,exists := mem[[2]int{i,c}]; exists {
		return res
	}
	if i == len(weight) {
		return 0
	}

	maxProfit := dfs(i+1, c, weight, profit, mem)
	newC := c - weight[i]
	if newC >= 0 {
		maxProfit = max(maxProfit, profit[i] + dfs(i+1, newC, weight, profit, mem))
	}
	mem[[2]int{i,c}] = maxProfit
	return maxProfit
}

func maximumProfit(profit []int, weight []int, capacity int) int {
	mem := make(map[[2]int]int)
	return dfs(0,capacity,weight,profit,mem)
}
