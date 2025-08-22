package provider

import (
	"noSQL/analytics/internal/repository/clickhouse/engine"
)

type Provider struct {
	engine *engine.Engine
}

func New(engine *engine.Engine) *Provider {
	return &Provider{
		engine: engine,
	}
}
