import (
	"slices"
	"cmp"
)

func merge(intervals [][]int) [][]int {
	// O(n log n)
	slices.SortFunc(intervals, func(a,b []int) int {
		return cmp.Compare(a[0],b[0])
	})

	if len(intervals) == 0 {
		return [][]int{}
	}

	out := [][]int{ intervals[0] }
	for i := 1 ; i < len(intervals) ; i++ {
		curr := intervals[i]
		last := out[len(out)-1]
		if curr[0] <= last[1] {
			out[len(out)-1][1] = max(curr[1], last[1])
		} else {
			out = append(out, curr)
		}
	}

	return out
}
