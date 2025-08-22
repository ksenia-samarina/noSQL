package clickhouse

import (
	"context"
	"database/sql"
)

type QueryEngine interface {
	RunQuery(ctx context.Context, sql string, args ...interface{}) (*sql.Rows, error)
	RunExec(ctx context.Context, sql string, args ...interface{}) (sql.Result, error)
}

type QueryEngineProvider interface {
	GetQueryEngine(ctx context.Context) QueryEngine
}
