package common

import (
	"reflect"
	"testing"

	commonservice "github.com/geetayuri/primo11/core/common/service"
	"github.com/geetayuri/primo11/data_provider/repositories"
)

// newService is a helper that builds a CommonService backed by a no-op repo.
func newService() *commonservice.CommonService {
	return commonservice.NewCommonService(repositories.NewCommonRepository())
}

// ─────────────────────────────────────────────────────────────────────────────
// TestMerge_TypicalCase
// collection1: [9 5 3]  (desc)
// collection2: [1 4 7]  (asc)
// collection3: [2 6 8]  (asc)
// expected:    [1 2 3 4 5 6 7 8 9]
// ─────────────────────────────────────────────────────────────────────────────
func TestMerge_TypicalCase(t *testing.T) {
	svc := newService()
	got := svc.Merge([]int{9, 5, 3}, []int{1, 4, 7}, []int{2, 6, 8})
	want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Merge() = %v, want %v", got, want)
	}
}

// ─────────────────────────────────────────────────────────────────────────────
// TestMerge_AllEmpty – three empty slices → empty result
// ─────────────────────────────────────────────────────────────────────────────
func TestMerge_AllEmpty(t *testing.T) {
	svc := newService()
	got := svc.Merge([]int{}, []int{}, []int{})
	if len(got) != 0 {
		t.Errorf("Merge(empty, empty, empty) = %v, want []", got)
	}
}














































































