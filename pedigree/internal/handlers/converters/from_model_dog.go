package converters

import (
	"noSQL/pedigree/internal/domains/pedigree/model"
	"noSQL/pedigree/pkg/pedigree_v1"
)

func FromModelDog(dog *model.DogPedigree) (*pedigree_v1.GetDogPedigreeOut, error) {
	relatives := make([]*pedigree_v1.DogRelative, 0, len(dog.Relatives))
	for _, relative := range dog.Relatives {
		relatives = append(relatives, &pedigree_v1.DogRelative{
			Male:       relative.Male,
			Name:       relative.Name,
			Pedigree:   relative.Pedigree,
			FatherId:   relative.FatherId,
			MotherId:   relative.MotherId,
			Generation: relative.Generation,
		})
	}
	outDog := pedigree_v1.GetDogPedigreeOut{
		Relatives: relatives,
	}
	return &outDog, nil
}
