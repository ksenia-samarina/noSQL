package provider

import (
	"noSQL/catalog/internal/repository/mongodb/engine"
)

type Provider struct {
	engine *engine.Engine
}

func New(engine *engine.Engine) *Provider {
	return &Provider{
		engine: engine,
	}
}
