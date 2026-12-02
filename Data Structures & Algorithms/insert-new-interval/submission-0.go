func insert(intervals [][]int, newInterval []int) [][]int {
	res := [][]int{}
	for i,interval := range intervals {
		if newInterval[1] < interval[0] {
			res = append(res, newInterval)
			res = append(res, intervals[i:]...)
			return res
		} else if newInterval[0] > interval[1] {
			res = append(res, interval)
		} else {
			newInterval = merge(interval,newInterval)
		}
	}
	res = append(res,newInterval)
	return res
}

func merge(a, b[]int) []int {
	return []int{
		min(a[0],b[0]),
		max(a[1],b[1]),
	}
}
