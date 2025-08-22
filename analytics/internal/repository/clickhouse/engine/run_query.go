package engine

import (
	"context"
	"database/sql"
)

func (e *Engine) RunQuery(ctx context.Context, sql string, args ...interface{}) (*sql.Rows, error) {
	rows, err := e.connection.Query(sql, args...)
	if err != nil {
		return nil, err
	}
	return rows, nil
}
