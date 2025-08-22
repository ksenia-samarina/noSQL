package model

type Dog struct {
	Name          string  `bson:"name"`
	KennelBreeder string  `bson:"kennel_breeder"`
	KennelOwner   string  `bson:"kennel_owner"`
	Color         string  `bson:"color"`
	Sex           bool    `bson:"sex"`
	DateBirth     string  `bson:"date_birth"`
	DateDeath     string  `bson:"date_death"`
	Pedigree      uint64  `bson:"pedigree"`
	Tattoo        string  `bson:"tattoo"`
	Chip          string  `bson:"chip"`
	City          string  `bson:"city"`
	Siblings      []int64 `bson:"siblings"`
	Height        uint64  `bson:"height"`
	Weight        uint64  `bson:"weight"`
	FatherId      uint64  `bson:"father_id"`
	MotherId      uint64  `bson:"mother_id"`
}
