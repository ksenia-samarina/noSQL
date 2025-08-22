package handlers

import (
	"noSQL/pedigree/internal/domains/pedigree"
	"noSQL/pedigree/pkg/pedigree_v1"
)

type PedigreeServer struct {
	pedigree_v1.UnimplementedPedigreeV1Server

	PedigreeDomain pedigree.Contract
}

func New(pedigreeDomain pedigree.Contract) *PedigreeServer {
	return &PedigreeServer{
		UnimplementedPedigreeV1Server: pedigree_v1.UnimplementedPedigreeV1Server{},
		PedigreeDomain:                pedigreeDomain,
	}
}
