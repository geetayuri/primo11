package repositories

// CommonRepository is the concrete implementation of ICommonRepository.
// Sorting is performed in-memory so no database handle is required.
type CommonRepository struct{}

// NewCommonRepository returns a new CommonRepository instance.
func NewCommonRepository() *CommonRepository {
	return &CommonRepository{}
}
