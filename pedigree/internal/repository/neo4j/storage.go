package neo4jdb

type Storage struct {
	QueryEngineProvider QueryEngineProvider
}

func New(queryEngineProvider QueryEngineProvider) *Storage {
	return &Storage{
		QueryEngineProvider: queryEngineProvider,
	}
}
