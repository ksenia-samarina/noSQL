package neo4jdb

import (
	"context"
	"log"
	"noSQL/pedigree/internal/domains/pedigree/model"
)

func (s *Storage) AddDogPedigree(ctx context.Context, dogData model.DogData) error {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)

	query := `
		MERGE (d:Dog {Pedigree: $pedigree})
			  SET d.Name = $name,
				  d.Male = $male,
				  d.FatherId = $fatherId,
				  d.MotherId = $motherId
			
			// Отец
			WITH d
			OPTIONAL MATCH (f:Dog {Pedigree: $fatherId})
			FOREACH (_ IN CASE WHEN $fatherId IS NOT NULL THEN [1] ELSE [] END |
				MERGE (f2:Dog {Pedigree: $fatherId})
				  ON CREATE SET f2.Male = true   // например, если уверены что отец — male
				MERGE (d)-[:FATHER]->(f2)
			)
			
			// Мать
			WITH d
			OPTIONAL MATCH (m:Dog {Pedigree: $motherId})
			FOREACH (_ IN CASE WHEN $motherId IS NOT NULL THEN [1] ELSE [] END |
				MERGE (m2:Dog {Pedigree: $motherId})
				  ON CREATE SET m2.Male = false  // мать — female
				MERGE (d)-[:MOTHER]->(m2)
			)
	`
	params := map[string]interface{}{
		"name":     dogData.Name,
		"male":     dogData.Male,
		"pedigree": dogData.Pedigree,
		"fatherId": dogData.FatherId,
		"motherId": dogData.MotherId,
	}
	_, err := engine.RunWriteQuery(ctx, []string{query}, params)
	if err != nil {
		return err
	}
	log.Printf("Dog %v was added\n", dogData.Name)
	return nil
}
