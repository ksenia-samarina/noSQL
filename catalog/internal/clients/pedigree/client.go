package pedigree

import (
	"google.golang.org/grpc"
	"noSQL/pedigree/pkg/pedigree_v1"
)

type Client struct {
	client pedigree_v1.PedigreeV1Client
}

func New(conn grpc.ClientConnInterface) *Client {
	return &Client{
		client: pedigree_v1.NewPedigreeV1Client(conn),
	}
}
