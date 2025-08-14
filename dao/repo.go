package dao

//import (
//	"context"
//	"errors"
//	"gin-server/connectDB"
//	"gin-server/model"
//	"go.mongodb.org/mongo-driver/bson"
//)

//	func GetUserByid(ctx context.Context, userid string) (model.Person, error) {
//		var person model.Person
//		filter := bson.M{"id": userid}
//		err := connectDB.ConnectDB().FindOne(ctx, filter).Decode(&person)
//		if err != nil {
//			return model.Person{}, errors.New("not found")
//		}
//		return person, nil
//	}
//
//func InsertDta(ctx context.Context, users []model.User) error {
//	collect := connectDB.ConnectDB()
//	var docs []interface{}
//	for _, user := range users {
//		docs = append(docs, user)
//	}
//	_, err := collect.InsertMany(ctx, docs)
//	if err != nil {
//		return err
//	}
//	return nil
//}
