package analytics

type Domain struct {
	storage Storage
}

func New(storage Storage) *Domain {
	return &Domain{storage: storage}
}
