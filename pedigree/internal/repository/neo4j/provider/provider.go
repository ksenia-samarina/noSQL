package provider

import (
	"noSQL/pedigree/internal/repository/neo4j/engine"
)

type Provider struct {
	engine *engine.Engine
}

func New(engine *engine.Engine) *Provider {
	return &Provider{
		engine: engine,
	}
}
