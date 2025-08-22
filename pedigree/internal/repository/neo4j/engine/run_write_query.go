package engine

import (
	"context"
	"github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

func (e *Engine) RunWriteQuery(ctx context.Context, queries []string, params map[string]interface{}, args ...interface{}) (neo4j.Result, error) {
	_, err := e.session.WriteTransaction(func(tx neo4j.Transaction) (interface{}, error) {
		for _, query := range queries {
			if _, err := tx.Run(query, params); err != nil {
				return nil, err
			}
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return nil, nil
}
