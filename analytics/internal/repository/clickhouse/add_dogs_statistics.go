package clickhouse

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

func (s *Storage) AddDogsStatistics(ctx context.Context, filePath string) error {
	engine := s.QueryEngineProvider.GetQueryEngine(ctx)
	// Читаем CSV
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatal("open csv error:", err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Fatal("close file error:", err)
		}
	}(file)

	reader := csv.NewReader(file)
	// Пропускаем заголовок
	_, err = reader.Read()
	if err != nil {
		log.Fatal("read header error:", err)
	}

	const batchSize = 10000
	batch := make([][]interface{}, 0, batchSize)
	total := 0

	for {
		record, err := reader.Read()
		if err != nil {
			break // EOF
		}

		// Преобразуем строки в подходящие типы
		name := record[0]
		kennelBreeder := record[1]
		sex := record[4]
		dateBirth, _ := time.Parse("2006-01-02", record[5])
		age := Age(dateBirth)

		height, _ := strconv.ParseUint(record[11], 10, 64)
		weight, _ := strconv.ParseUint(record[12], 10, 64)

		batch = append(batch, []interface{}{name, kennelBreeder, sex, age, weight, height})

		if len(batch) == batchSize {
			if err := InsertBatchDogs(ctx, batch, engine); err != nil {
				log.Fatal("insert batch error:", err)
			}
			total += len(batch)
			log.Printf("✅ inserted %d rows", total)
			batch = batch[:0]
		}
	}

	// Последний батч
	if len(batch) > 0 {
		if err := InsertBatchDogs(ctx, batch, engine); err != nil {
			log.Fatal("insert last batch error:", err)
		}
		total += len(batch)
		log.Printf("✅ inserted last %d rows (total %d)", len(batch), total)
	}
	return nil
}

func InsertBatchDogs(ctx context.Context, rows [][]interface{}, engine QueryEngine) error {
	if len(rows) == 0 {
		return nil
	}

	values := make([]string, 0, len(rows))
	args := make([]interface{}, 0, len(rows)*6)

	for _, row := range rows {
		values = append(values, "(?, ?, ?, ?, ?, ?)")
		args = append(args, row...)
	}

	query := fmt.Sprintf(
		"INSERT INTO catalog (name, kennel_breeder, sex, age, weight, height) VALUES %s",
		strings.Join(values, ","),
	)

	_, err := engine.RunExec(ctx, query, args...)
	return err
}

func Age(birth time.Time) uint64 {
	now := time.Now()
	years := now.Year() - birth.Year()

	// Если день рождения ещё не наступил в этом году → уменьшаем на 1
	if now.Month() < birth.Month() ||
		(now.Month() == birth.Month() && now.Day() < birth.Day()) {
		years--
	}

	return uint64(years)
}
