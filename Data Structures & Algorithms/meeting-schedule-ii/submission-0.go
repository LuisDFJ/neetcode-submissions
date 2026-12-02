/**
 * Definition of Interval:
 * type Interval struct {
 *    start int
 *    end   int
 * }
 */
import (
	"slices"
)

func minMeetingRooms(intervals []Interval) int {
	// O( n log n )
	start,end := init_arrays(intervals)

	i,j:= 0,0
	maxMeetings := 0
	currMeetings := 0
	for i < len(start) {
		if end[j] <= start[i] {
			j ++ 
			currMeetings --
		} else {
			i ++ 
			currMeetings ++
		}
		maxMeetings = max(maxMeetings, currMeetings)
	}

	return maxMeetings
}

func init_arrays(intervals []Interval) (start []int, end []int) {
	for _,interval := range intervals {
		start = append(start, interval.start)
		end = append(end, interval.end)
	}
	slices.Sort(start)
	slices.Sort(end)
	return start, end
}
