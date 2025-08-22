package engine

import (
	"context"
	"database/sql"
	"noSQL/analytics/internal/repository/clickhouse"
)

type Engine struct {
	connection *sql.DB
}

func (e *Engine) GetQueryEngine(ctx context.Context) clickhouse.QueryEngine {
	return e
}

func New(connection *sql.DB) *Engine {
	return &Engine{
		connection: connection,
	}
}
