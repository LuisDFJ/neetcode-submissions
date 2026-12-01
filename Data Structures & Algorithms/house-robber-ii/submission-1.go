func dfs(i int, nums []int, flag bool, mem map[Id]int) int {
	if i >= len(nums) || (flag && i == len(nums)-1) {
		return 0
	}
	if v,exists := mem[Id{i,flag}]; exists {
		return v
	}
	res := max(
		nums[i] + dfs(i+2, nums, flag || i == 0, mem),
		dfs(i+1, nums, flag, mem),
	)
	mem[Id{i,flag}] = res
	return res
}

type Id struct {
	i int
	f bool
}

func rob(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	}
	mem := make(map[Id]int)
	return max(
		dfs(0,nums,true,mem),
		dfs(1,nums,false,mem),
	)
}
