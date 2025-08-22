package converters

import (
	"noSQL/catalog/internal/domains/catalog/model"
	"noSQL/catalog/pkg/catalog_v1"
)

func FromModelDog(dog *model.Dog) (*catalog_v1.GetDogOut, error) {
	outDog := catalog_v1.GetDogOut{
		Name:          dog.Name,
		KennelBreeder: dog.KennelBreeder,
		KennelOwner:   dog.KennelOwner,
		Color:         dog.Color,
		Sex:           dog.Sex,
		DateBirth:     dog.DateBirth,
		DateDeath:     dog.DateDeath,
		Pedigree:      dog.Pedigree,
		Tattoo:        dog.Tattoo,
		Chip:          dog.Chip,
		City:          dog.City,
		FatherId:      dog.FatherId,
		MotherId:      dog.MotherId,
		Siblings:      dog.Siblings,
		Height:        dog.Height,
		Weight:        dog.Weight,
	}
	return &outDog, nil
}
