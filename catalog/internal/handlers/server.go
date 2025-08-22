package handlers

import (
	"noSQL/catalog/internal/domains/catalog"
	"noSQL/catalog/pkg/catalog_v1"
)

type CatalogServer struct {
	catalog_v1.UnimplementedCatalogV1Server

	CatalogDomain catalog.Contract
}

func New(catalogDomain catalog.Contract) *CatalogServer {
	return &CatalogServer{
		UnimplementedCatalogV1Server: catalog_v1.UnimplementedCatalogV1Server{},
		CatalogDomain:                catalogDomain,
	}
}
