package engine

import (
	"context"
	"database/sql"
)

func (e *Engine) RunExec(ctx context.Context, sql string, args ...interface{}) (sql.Result, error) {
	result, err := e.connection.ExecContext(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return result, nil
}
