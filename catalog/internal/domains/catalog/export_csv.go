package catalog

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"sync"
)

func (d *Domain) ExportCsv(ctx context.Context) error {
	dogsFile, _ := os.Create("/data/dogs.csv")
	defer func(dogsFile *os.File) {
		err := dogsFile.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(dogsFile)

	dogsWriter := csv.NewWriter(dogsFile)
	defer dogsWriter.Flush()
	err := dogsWriter.Write([]string{"Pedigree", "Name", "Male", "FatherId", "MotherId"})
	if err != nil {
		return err
	}

	relationsFile, _ := os.Create("/data/relations.csv")
	defer func(relationsFile *os.File) {
		err := relationsFile.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(relationsFile)

	relWriter := csv.NewWriter(relationsFile)
	defer relWriter.Flush()
	err = relWriter.Write([]string{"Pedigree", "FatherId", "MotherId"})
	if err != nil {
		return err
	}

	dogsChan := make(chan [][]string, batchSizeExp*workersCntExp)
	relsChan := make(chan [][]string, batchSizeExp*workersCntExp)
	err = d.storage.ExportCsv(ctx, dogsChan, relsChan)
	if err != nil {
		return err
	}

	wg := sync.WaitGroup{}

	wg.Add(1)
	go func() {
		mu := sync.Mutex{}
		defer wg.Done()
		for dogBatch := range dogsChan {
			log.Printf("DogBatch size: %d\n", len(dogBatch))
			mu.Lock()
			err := dogsWriter.WriteAll(dogBatch)
			if err != nil {
				log.Fatal(err)
			}
			mu.Unlock()
		}
	}()
	wg.Add(1)
	go func() {
		mu := sync.Mutex{}
		defer wg.Done()
		for relBatch := range relsChan {
			log.Printf("RelBatch size: %d\n", len(relBatch))
			mu.Lock()
			err := relWriter.WriteAll(relBatch)
			if err != nil {
				log.Fatal(err)
			}
			mu.Unlock()
		}
	}()
	wg.Wait()
	fmt.Println("CSV для Neo4j сформированы: dogs.csv и relations.csv")
	return nil
}
