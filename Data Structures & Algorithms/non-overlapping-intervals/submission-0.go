import (
	"slices"
	"cmp"
)

func eraseOverlapIntervals(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}

	slices.SortFunc(intervals, func(a,b []int) int {  return cmp.Compare(a[0],b[0]) })

	count := 0
	last := intervals[0]
	for i := 1 ; i < len(intervals) ; i ++ {
		curr := intervals[i]
		if curr[0] < last[1] {
			count ++
			if curr[1] < last[1] {
				last = curr
			}
		} else {
			last = curr
		}
	}

	return count
    
}
