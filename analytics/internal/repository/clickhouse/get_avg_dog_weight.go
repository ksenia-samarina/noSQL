package clickhouse

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

func (s *Storage) GetAvgDogWeight(ctx context.Context) (uint64, error) {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)
	rows, err := engine.RunQuery(ctx, `SELECT avg(weight) FROM catalog`)
	if err != nil {
		return 0, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(rows)

	var avgWeight float64
	if rows.Next() {
		if err := rows.Scan(&avgWeight); err != nil {
			return 0, err
		}
	}
	fmt.Printf("GetAvgDogWeight: %v\n", avgWeight)
	return uint64(avgWeight), nil
}
