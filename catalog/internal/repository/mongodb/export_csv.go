package mongodb

import (
	"context"
	"fmt"
	"log"
	"noSQL/catalog/internal/domains/catalog/model"
	"strconv"
	"sync"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func (s *Storage) ExportCsv(ctx context.Context, dogsChan chan [][]string, dogsRelChan chan [][]string) error {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)
	filter := bson.D{}

	cursor, err := engine.Find(ctx, filter, options.Find().SetBatchSize(batchSize))
	defer func(cursor *mongo.Cursor, ctx context.Context) {
		err := cursor.Close(ctx)
		if err != nil {
			log.Fatal(err)
		}
	}(cursor, ctx)
	if err != nil {
		return err
	}

	dogBatch := make([]model.Dog, 0, batchSize)
	wg := sync.WaitGroup{}

	processBatch := func(batch []model.Dog) {
		defer wg.Done()
		var localDogs [][]string
		var localRels [][]string

		for _, dog := range batch {
			maleStr := "false"
			if dog.Sex == true {
				maleStr = "true"
			}
			father := dog.FatherId
			mother := dog.MotherId

			localDogs = append(localDogs, []string{strconv.FormatUint(dog.Pedigree, 10), dog.Name, maleStr, strconv.FormatUint(father, 10), strconv.FormatUint(mother, 10)})

			localRels = append(localRels, []string{strconv.FormatUint(dog.Pedigree, 10), strconv.FormatUint(father, 10), strconv.FormatUint(mother, 10)})
		}

		dogsChan <- localDogs
		dogsRelChan <- localRels
		log.Printf("Отправлен батч размером %d\n", len(batch))
	}

	for cursor.Next(ctx) {
		var dog model.Dog
		if err := cursor.Decode(&dog); err != nil {
			return err
		}
		dogBatch = append(dogBatch, dog)

		if len(dogBatch) >= batchSize {
			batchCopy := make([]model.Dog, batchSize)
			copy(batchCopy, dogBatch)
			wg.Add(1)
			go processBatch(batchCopy)
			dogBatch = dogBatch[:0]
		}
	}
	if len(dogBatch) > 0 {
		wg.Add(1)
		go processBatch(dogBatch)
	}
	wg.Wait()
	close(dogsChan)
	close(dogsRelChan)
	fmt.Println("Батчи для Neo4j сформированы: dogs и relations")
	return nil
}
