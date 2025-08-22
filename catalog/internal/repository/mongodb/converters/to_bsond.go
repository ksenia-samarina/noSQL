package converters

import "go.mongodb.org/mongo-driver/bson"

func ToBsonD(obj interface{}) (doc bson.D, err error) {
	data, err := bson.Marshal(obj)
	if err != nil {
		return
	}
	err = bson.Unmarshal(data, &doc)
	return doc, err
}
