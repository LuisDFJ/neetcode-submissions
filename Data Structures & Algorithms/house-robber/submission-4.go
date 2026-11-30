func dfs(i,total int, nums []int, mem map[[2]int]int ) int {
	if t,exists := mem[[2]int{i,total}]; exists {
		return t
	}
	if i >= len(nums) {
		return total
	}

	res := max(
		dfs(i+2,total+nums[i], nums, mem),
		dfs(i+1,total, nums, mem),
	)

	mem[[2]int{i,total}] = res

	return res
}

func rob(nums []int) int {
	mem := make( map[[2]int] int )
	return dfs(0,0,nums, mem)
}
