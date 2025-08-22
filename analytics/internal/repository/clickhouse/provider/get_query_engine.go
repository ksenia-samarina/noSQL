package provider

import (
	"context"
	"noSQL/analytics/internal/repository/clickhouse"
)

func (p *Provider) GetQueryEngine(ctx context.Context) clickhouse.QueryEngine {
	return p.engine
}
