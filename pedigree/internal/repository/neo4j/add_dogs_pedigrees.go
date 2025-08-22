package neo4jdb

import (
	"context"
	"log"
	"noSQL/pedigree/internal/domains/pedigree/model"
)

func (s *Storage) AddDogsPedigrees(ctx context.Context, dogsData []model.DogData) error {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)

	query := `
		UNWIND $dogs AS dog
		// Создаём/обновляем собаку
		MERGE (d:Dog {Pedigree: dog.pedigree})
		 SET d.Name     = dog.name,
			  d.Male     = dog.male,
			  d.FatherId = dog.fatherId,
			  d.MotherId = dog.motherId
		
		// Отец
		FOREACH (_ IN CASE WHEN dog.fatherId IS NOT NULL AND dog.fatherId <> 0 THEN [1] ELSE [] END |
			MERGE (f:Dog {Pedigree: dog.fatherId})
			  ON CREATE SET f += {Pedigree: dog.fatherId, Male: true}
			MERGE (d)-[:FATHER]->(f)
		)
		
		// Мать
		FOREACH (_ IN CASE WHEN dog.motherId IS NOT NULL AND dog.motherId <> 0 THEN [1] ELSE [] END |
			MERGE (m:Dog {Pedigree: dog.motherId})
			  ON CREATE SET m += {Pedigree: dog.motherId, Male: false}
			MERGE (d)-[:MOTHER]->(m)
		)
	`
	var dogsBatch []map[string]interface{}
	for _, d := range dogsData {
		dogsBatch = append(dogsBatch, map[string]interface{}{
			"name":     d.Name,
			"male":     d.Male,
			"pedigree": d.Pedigree,
			"fatherId": d.FatherId,
			"motherId": d.MotherId,
		})
	}
	//log.Printf("batch add dogs pedigrees: %v", dogsBatch)

	params := map[string]interface{}{
		"dogs": dogsBatch,
	}

	_, err := engine.RunWriteQuery(ctx, []string{query}, params)
	if err != nil {
		return err
	}
	log.Printf("Dogs were added\n")
	return nil
}
