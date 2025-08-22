package clickhouse

import (
	"context"
	"database/sql"
	"fmt"
	"log"
)

func (s *Storage) GetAvgDogAge(ctx context.Context) (uint64, error) {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)
	rows, err := engine.RunQuery(ctx, `SELECT avg(age) FROM catalog`)
	if err != nil {
		return 0, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(rows)

	var avgAge float64
	if rows.Next() {
		if err := rows.Scan(&avgAge); err != nil {
			return 0, err
		}
	}
	fmt.Printf("GetAvgDogAge: %v\n", avgAge)
	return uint64(avgAge), nil
}
