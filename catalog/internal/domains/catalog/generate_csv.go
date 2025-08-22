package catalog

import (
	"context"
	"encoding/csv"
	"fmt"
	"log"
	"math/rand"
	"noSQL/catalog/internal/domains/catalog/model"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func (d *Domain) GenerateCsv(ctx context.Context) error {
	dogsFiles, err := os.Create("/data/generated_dogs.csv")
	if err != nil {
		return err
	}
	defer func() {
		if err := dogsFiles.Close(); err != nil {
			log.Println("close file error:", err)
		}
	}()

	dogsWriter := csv.NewWriter(dogsFiles)
	defer dogsWriter.Flush()

	// заголовки
	if err := dogsWriter.Write([]string{"Name", "KennelBreeder", "KennelOwner", "Color", "Sex", "DateBirth", "Pedigree", "Tattoo", "Chip", "City", "Siblings", "Height", "Weight", "FatherId", "MotherId"}); err != nil {
		return err
	}

	var wg sync.WaitGroup
	mu := sync.Mutex{}

	dogsChan := make(chan []string, batchSizeGen*workersCntGen)

	for w := 1; w <= workersCntGen; w++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()
			existedDogs := make([]model.Dog, 0)

			for {
				i := atomic.AddUint64(&globalPedigreeID, 1) - 1
				if i >= totalRecordsGen {
					return
				}

				dog := generateDog(existedDogs, i)
				existedDogs = append(existedDogs, dog)

				convertedDog := []string{
					dog.Name,
					dog.KennelBreeder,
					dog.KennelOwner,
					dog.Color,
					BoolSexToStringSex(dog.Sex),
					dog.DateBirth,
					strconv.FormatUint(dog.Pedigree, 10),
					dog.Tattoo,
					dog.Chip,
					dog.City,
					IntSliceToStringSlice(dog.Siblings),
					strconv.FormatUint(dog.Height, 10),
					strconv.FormatUint(dog.Weight, 10),
					strconv.FormatUint(dog.FatherId, 10),
					strconv.FormatUint(dog.MotherId, 10),
				}

				dogsChan <- convertedDog
			}
		}(w)
	}

	collectorSync := make(chan struct{}, 1)
	go func() {
		batch := make([][]string, 0, batchSizeGen)

		for dog := range dogsChan {
			batch = append(batch, dog)

			if len(batch) >= batchSizeGen {
				mu.Lock()
				if err := dogsWriter.WriteAll(batch); err != nil {
					log.Fatal(err)
				}
				dogsWriter.Flush()
				mu.Unlock()

				batch = batch[:0]
			}
		}

		if len(batch) > 0 {
			mu.Lock()
			if err := dogsWriter.WriteAll(batch); err != nil {
				log.Fatal(err)
			}
			dogsWriter.Flush()
			mu.Unlock()
			fmt.Printf("Inserted last %d dogs\n", len(batch))
		}

		collectorSync <- struct{}{}
	}()

	wg.Wait()
	close(dogsChan)

	<-collectorSync

	fmt.Println("All dogs generated and inserted")
	return nil
}

var globalPedigreeID uint64 = 0

func generateDog(existedDogs []model.Dog, idx uint64) model.Dog {
	sex := []bool{true, false}[rand.Intn(2)]
	birthDate := time.Now().AddDate(-rand.Intn(15), 0, 0)

	var fatherID, motherID uint64

	if idx >= foundersCntGen {
		var males []model.Dog
		var females []model.Dog

		for _, d := range existedDogs {
			dogBirthDate, _ := time.Parse("2006-01-02", d.DateBirth)
			if dogBirthDate.Before(birthDate.AddDate(-1, 0, 0)) {
				if d.Sex == true {
					males = append(males, d)
				} else {
					females = append(females, d)
				}
			}
		}

		if len(males) > 0 && len(females) > 0 {
			father := males[rand.Intn(len(males))]
			mother := females[rand.Intn(len(females))]
			fatherID = father.Pedigree
			motherID = mother.Pedigree
		}
	}

	pedigreeID := idx + 1

	return model.Dog{
		Name:          fmt.Sprintf("Dog_%d", rand.Intn(1_000_000)),
		KennelBreeder: fmt.Sprintf("Breeder_%d", rand.Intn(1_000)),
		KennelOwner:   fmt.Sprintf("Owner_%d", rand.Intn(1_000)),
		Color:         []string{"black", "white", "brown", "golden"}[rand.Intn(4)],
		Sex:           sex,
		DateBirth:     birthDate.Format("2006-01-02"),
		Pedigree:      pedigreeID,
		Tattoo:        fmt.Sprintf("T%05d", rand.Intn(100000)),
		Chip:          fmt.Sprintf("C%010d", rand.Intn(1000000000)),
		City:          []string{"Moscow", "St.Petersburg", "Chelyabinsk", "Volgograd", "Velika Novgorod"}[rand.Intn(5)],
		Siblings:      []int64{rand.Int63(), rand.Int63()},
		Height:        uint64(rand.Intn(80) + 20),
		Weight:        uint64(rand.Intn(50) + 5),
		FatherId:      fatherID,
		MotherId:      motherID,
	}
}

func IntSliceToStringSlice(intSlice []int64) string {
	stringSlice := make([]string, len(intSlice))
	for i, v := range intSlice {
		stringSlice[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(stringSlice, ",")
}

func BoolSexToStringSex(boolSex bool) string {
	if boolSex == true {
		return "male"
	}
	return "female"
}
