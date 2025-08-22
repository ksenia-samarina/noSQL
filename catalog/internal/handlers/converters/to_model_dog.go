package converters

import (
	"noSQL/catalog/internal/domains/catalog/model"
	"noSQL/catalog/pkg/catalog_v1"
)

func ToModelDog(in *catalog_v1.AddDogIn) (dog model.Dog, err error) {
	dog = model.Dog{
		Name:          in.Name,
		KennelBreeder: in.KennelBreeder,
		KennelOwner:   in.KennelOwner,
		Color:         in.Color,
		Sex:           in.Sex,
		DateBirth:     in.DateBirth,
		DateDeath:     in.DateDeath,
		Pedigree:      in.Pedigree,
		Tattoo:        in.Tattoo,
		Chip:          in.Chip,
		City:          in.City,
		FatherId:      in.FatherId,
		MotherId:      in.MotherId,
		Siblings:      in.Siblings,
		Height:        in.Height,
		Weight:        in.Weight,
	}
	return dog, nil
}
