package service

import "math"

// Merge combines three integer slices and returns a single slice sorted ascending.
//
// Preconditions:
//   - collection1 is sorted descending (max → min)
//   - collection2 is sorted ascending  (min → max)
//   - collection3 is sorted ascending  (min → max)
//
// The function iterates collection1 in reverse so all three inputs are
// treated as ascending sequences, then performs a linear three-way merge.
func (s *CommonService) Merge(collection1, collection2, collection3 []int) []int {
	result := make([]int, 0, len(collection1)+len(collection2)+len(collection3))

	// i walks collection1 backwards (descending → ascending)
	i := len(collection1) - 1
	j := 0
	k := 0

	for i >= 0 || j < len(collection2) || k < len(collection3) {
		c1 := math.MaxInt
		if i >= 0 {
			c1 = collection1[i]
		}
		c2 := math.MaxInt
		if j < len(collection2) {
			c2 = collection2[j]
		}
		c3 := math.MaxInt
		if k < len(collection3) {
			c3 = collection3[k]
		}

		switch {
		case c1 <= c2 && c1 <= c3:
			result = append(result, c1)
			i--
		case c2 <= c1 && c2 <= c3:
			result = append(result, c2)
			j++
		default:
			result = append(result, c3)
			k++
		}
	}

	return result
}
