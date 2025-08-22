package engine

import (
	"context"
	neo4jdb "noSQL/pedigree/internal/repository/neo4j"

	"github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

type Engine struct {
	session neo4j.Session
}

func (e *Engine) GetQueryEngine(ctx context.Context) neo4jdb.QueryEngine {
	return e
}

func New(session neo4j.Session) *Engine {
	return &Engine{
		session: session,
	}
}
