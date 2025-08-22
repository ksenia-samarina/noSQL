package handlers

import (
	"context"
	"fmt"
	"log"
	"noSQL/pedigree/internal/handlers/converters"
	"noSQL/pedigree/pkg/pedigree_v1"
)

func (ps *PedigreeServer) GetDogPedigree(ctx context.Context, in *pedigree_v1.GetDogPedigreeIn) (*pedigree_v1.GetDogPedigreeOut, error) {
	modelPedigree, err := ps.PedigreeDomain.GetDogPedigree(ctx, in.Pedigree)
	if err != nil {
		log.Println("Error get pedigree:", err)
		return nil, fmt.Errorf("error get pedigree: %v", err)
	}
	log.Printf("model dog pedigree: %v", modelPedigree)
	pedigree, err := converters.FromModelDog(modelPedigree)
	if err != nil {
		log.Println("Error convert model pedigree:", err)
		return nil, fmt.Errorf("error convert model pedigree: %v", err)
	}
	log.Printf("dog pedigree: %v", pedigree)
	return pedigree, nil
}
