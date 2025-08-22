package provider

import (
	"context"
	"noSQL/catalog/internal/repository/mongodb"
)

func (p *Provider) GetQueryEngine(ctx context.Context) mongodb.QueryEngine {
	return p.engine
}
