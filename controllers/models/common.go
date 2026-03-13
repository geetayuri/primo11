package models

// SortingRequest is the request body for POST /sorting.
//
// Constraints expected by the service layer:
//   - Collection1 must be sorted descending (max → min)
//   - Collection2 must be sorted ascending  (min → max)
//   - Collection3 must be sorted ascending  (min → max)
type SortingRequest struct {
	Collection1 []int `json:"collection_1" validate:"required"`
	Collection2 []int `json:"collection_2" validate:"required"`
	Collection3 []int `json:"collection_3" validate:"required"`
}
