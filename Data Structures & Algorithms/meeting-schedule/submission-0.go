/**
 * Definition of Interval:
 * type Interval struct {
 *    start int
 *    end   int
 * }
 */
import (
	"slices"
	"cmp"
)

func canAttendMeetings(intervals []Interval) bool {
	slices.SortFunc(intervals, func(a,b Interval) int { return cmp.Compare(a.start, b.start) })

	for i := 1 ; i < len(intervals) ; i ++ {
		a,b := intervals[i-1], intervals[i]
		if b.start < a.end {
			return false
		}
	}
	return true
}
