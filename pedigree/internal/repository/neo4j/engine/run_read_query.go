package engine

import (
	"context"
	"github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

func (e *Engine) RunReadQuery(ctx context.Context, query string, params map[string]interface{}, args ...interface{}) ([]neo4j.Record, error) {
	result, err := e.session.ReadTransaction(func(tx neo4j.Transaction) (interface{}, error) {
		records, err := tx.Run(query, params)
		if err != nil {
			return nil, err
		}

		var allRecords []neo4j.Record
		for records.Next() {
			allRecords = append(allRecords, *records.Record())
		}

		if err = records.Err(); err != nil {
			return nil, err
		}
		return allRecords, nil
	})
	if err != nil {
		return nil, err
	}
	return result.([]neo4j.Record), nil
}
