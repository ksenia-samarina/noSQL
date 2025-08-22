package model

type DogData struct {
	Name     string
	Male     bool
	Pedigree uint64
	FatherId uint64
	MotherId uint64
}

type DogPedigree struct {
	Relatives []*DogRelative
}

type DogRelative struct {
	Male       bool
	Name       string
	Pedigree   int64
	FatherId   int64
	MotherId   int64
	Generation int64
}
