package neo4jdb

import (
	"context"
	"fmt"
	"log"
)

func (s *Storage) AddDogsPedigreesCsv(ctx context.Context, fileDogPath string, fileRelPath string, batchSize uint64) error {
	log.Printf("Started adding dogs\n")
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)

	queryLoadDogs := fmt.Sprintf(`
		LOAD CSV WITH HEADERS FROM 'file:///%s' AS row
		CALL {
		  WITH row
		  MERGE (d:Dog {Pedigree: row.Pedigree})
		  SET d.Name = row.Name,
			  d.Male = row.Male,
			  d.FatherId = row.FatherId,
              d.MotherId = row.MotherId
		} IN TRANSACTIONS OF %d ROWS
	`, fileDogPath, batchSize)
	queryRel := fmt.Sprintf(`
		LOAD CSV WITH HEADERS FROM 'file:///%s' AS row
		CALL {
		  WITH row
		  MATCH (d:Dog {Pedigree: row.Pedigree})
		  OPTIONAL MATCH (f:Dog {Pedigree: row.FatherId})
		  OPTIONAL MATCH (m:Dog {Pedigree: row.MotherId})
		  FOREACH (_ IN CASE WHEN f IS NOT NULL THEN [1] ELSE [] END |
			MERGE (d)-[:FATHER]->(f)
		  )
		  FOREACH (_ IN CASE WHEN m IS NOT NULL THEN [1] ELSE [] END |
			MERGE (d)-[:MOTHER]->(m)
		  )
		} IN TRANSACTIONS OF %d ROWS
	`, fileRelPath, batchSize)
	queryIndex := `
		CREATE CONSTRAINT dog_pedigree_unique IF NOT EXISTS
		FOR (d:Dog) REQUIRE d.Pedigree IS UNIQUE;
	`
	params := map[string]interface{}{}
	session, err := engine.GetSession(ctx)
	if err != nil {
		return err
	}
	result, err := session.Run(queryIndex, params)
	if err != nil {
		return err
	}
	_, err = result.Consume()
	if err != nil {
		return err
	}
	_, err = session.Run(queryLoadDogs, params)
	if err != nil {
		return err
	}
	_, err = result.Consume()
	if err != nil {
		return err
	}
	_, err = session.Run(queryRel, params)
	if err != nil {
		return err
	}
	_, err = result.Consume()
	if err != nil {
		return err
	}
	log.Printf("Dogs were added\n")
	return nil
}
