package challenge

import "sort"

func Merge(intervals [][2]int) [][2]int {
	normalized := make([][2]int, len(intervals))
	for i, interval := range intervals {
		if interval[0] > interval[1] {
			interval[0], interval[1] = interval[1], interval[0]
		}
		normalized[i] = interval
	}

	sort.Slice(normalized, func(i, j int) bool {
		if normalized[i][0] == normalized[j][0] {
			return normalized[i][1] < normalized[j][1]
		}
		return normalized[i][0] < normalized[j][0]
	})

	merged := make([][2]int, 0, len(normalized))
	for _, interval := range normalized {
		if len(merged) == 0 || interval[0] > merged[len(merged)-1][1] {
			merged = append(merged, interval)
		} else if interval[1] > merged[len(merged)-1][1] {
			merged[len(merged)-1][1] = interval[1]
		}
	}
	return merged
}