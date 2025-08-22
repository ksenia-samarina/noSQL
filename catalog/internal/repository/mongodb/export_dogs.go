package mongodb

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"noSQL/catalog/internal/domains/catalog/model"
	"os"
	"strconv"
	"strings"
)

func (s *Storage) ExportDogs(ctx context.Context) error {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)

	// Открываем CSV
	file, err := os.Open("/data/generated_dogs.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(file)

	reader := csv.NewReader(file)
	rows, err := reader.ReadAll()
	if err != nil {
		log.Fatal(err)
	}

	// Пропускаем заголовок
	rows = rows[1:]

	// Батчевый insert
	batchSize := 1000
	var batch []interface{}

	for i, row := range rows {
		male := StringSexToBoolSex(row[4])
		pedigree, _ := strconv.ParseUint(row[6], 10, 64)
		siblings, _ := StringToIntSlice(row[10])
		height, _ := strconv.ParseUint(row[11], 10, 64)
		weight, _ := strconv.ParseUint(row[12], 10, 64)
		fatherId, _ := strconv.ParseUint(row[13], 10, 64)
		motherId, _ := strconv.ParseUint(row[14], 10, 64)
		dog := model.Dog{
			Name:          row[0],
			KennelBreeder: row[1],
			KennelOwner:   row[2],
			Color:         row[3],
			Sex:           male,
			DateBirth:     row[5],
			DateDeath:     "",
			Pedigree:      pedigree,
			Tattoo:        row[7],
			Chip:          row[8],
			City:          row[9],
			Siblings:      siblings,
			Height:        height,
			Weight:        weight,
			FatherId:      fatherId,
			MotherId:      motherId,
		}

		batch = append(batch, dog)

		if len(batch) >= batchSize {
			_, err := engine.InsertMany(ctx, batch)
			if err != nil {
				log.Fatal(err)
			}
			fmt.Printf("Inserted batch up to row %d\n", i+1)
			batch = batch[:0] // очищаем batch
		}
	}
	// Последний хвост
	if len(batch) > 0 {
		_, err := engine.InsertMany(ctx, batch)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Inserted last batch")
	}
	fmt.Println("CSV импортирован в MongoDB")
	return nil
}

func StringToIntSlice(s string) ([]int64, error) {
	if s == "" {
		return []int64{}, nil
	}

	parts := strings.Split(s, ",")
	result := make([]int64, len(parts))

	for i, p := range parts {
		val, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err != nil {
			return nil, err
		}
		result[i] = val
	}

	return result, nil
}

func StringSexToBoolSex(stringSex string) bool {
	if stringSex == "male" {
		return true
	}
	return false
}
