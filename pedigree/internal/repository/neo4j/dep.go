package neo4jdb

import (
	"context"

	"github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

type QueryEngine interface {
	RunWriteQuery(ctx context.Context, query []string, params map[string]interface{}, args ...interface{}) (neo4j.Result, error)
	RunReadQuery(ctx context.Context, query string, params map[string]interface{}, args ...interface{}) ([]neo4j.Record, error)
	GetSession(ctx context.Context) (neo4j.Session, error)
}

type QueryEngineProvider interface {
	GetQueryEngine(ctx context.Context) QueryEngine
}
