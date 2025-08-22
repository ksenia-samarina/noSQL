package converters

import (
	"noSQL/pedigree/internal/domains/pedigree/model"
	"noSQL/pedigree/pkg/pedigree_v1"
)

func ToModelDogData(in *pedigree_v1.AddDogPedigreeIn) (dog model.DogData, err error) {
	dog = model.DogData{
		Name:     in.Name,
		Pedigree: in.Pedigree,
		Male:     in.Male,
		FatherId: in.FatherId,
		MotherId: in.MotherId,
	}
	return dog, nil
}
