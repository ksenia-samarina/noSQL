package catalog

type Domain struct {
	pedigreeClient  PedigreeClient
	analyticsClient AnalyticsClient
	storage         Storage
}

func New(storage Storage, pedigreeClient PedigreeClient, analyticsClient AnalyticsClient) *Domain {
	return &Domain{
		storage:         storage,
		pedigreeClient:  pedigreeClient,
		analyticsClient: analyticsClient,
	}
}
