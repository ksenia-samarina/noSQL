package neo4jdb

import (
	"context"
	"fmt"
	"noSQL/pedigree/internal/domains/pedigree/model"
	"noSQL/pedigree/internal/repository/neo4j/converters"
)

func (s *Storage) GetDogPedigree(ctx context.Context, dogPedigree string) (*model.DogPedigree, error) {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)

	query := `
        MATCH (d:Dog {Pedigree: $pedigree})
		MATCH path = (d)-[:FATHER|MOTHER*1..3]->(ancestor:Dog)
		WITH ancestor, length(path) AS depth
		ORDER BY depth ASC
		RETURN collect({
		  Name: ancestor.Name,
		  Male: ancestor.Male,
		  Pedigree: ancestor.Pedigree,
		  FatherId: ancestor.FatherId,
		  MotherId: ancestor.MotherId,
		  Generation: depth
		}) AS dogs
	`

	params := map[string]any{
		"pedigree": dogPedigree,
	}
	records, err := engine.RunReadQuery(ctx, query, params)
	if err != nil {
		return nil, err
	}

	if len(records) == 0 {
		// Нет записей — результат пуст
		return &model.DogPedigree{Relatives: []*model.DogRelative{}}, nil
	}

	// Ожидаем, что вернулся один результат, с ключом "dogs"
	record := records[0]
	dogsRaw, ok := record.Get("dogs")
	if !ok {
		return nil, fmt.Errorf("result missing 'dogs' field")
	}

	// Преобразуем в слайс интерфейсов
	dogList, ok := dogsRaw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected type for dogs: %T", dogsRaw)
	}

	var relatives []*model.DogRelative
	for _, dogItem := range dogList {
		dogMap, ok := dogItem.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid dog data format: %T", dogItem)
		}

		//log.Printf("DOG MAP: %+v", dogMap)
		name, _ := dogMap["Name"].(string)
		male := converters.AsBool(dogMap["Male"])
		pedigree := converters.AsInt64(dogMap["Pedigree"])
		fatherId := converters.AsInt64(dogMap["FatherId"])
		motherId := converters.AsInt64(dogMap["MotherId"])
		generation, _ := dogMap["Generation"].(int64)

		//log.Printf("DOG after cast: %v, %v", fatherId, motherId)

		relatives = append(relatives, &model.DogRelative{
			Name:       name,
			Male:       male,
			Pedigree:   pedigree,
			FatherId:   fatherId,
			MotherId:   motherId,
			Generation: generation,
		})
	}

	return &model.DogPedigree{Relatives: relatives}, nil
}
