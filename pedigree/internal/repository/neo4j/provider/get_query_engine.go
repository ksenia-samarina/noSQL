package provider

import (
	"context"
	neo4jdb "noSQL/pedigree/internal/repository/neo4j"
)

func (p *Provider) GetQueryEngine(ctx context.Context) neo4jdb.QueryEngine {
	return p.engine
}
