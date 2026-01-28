package user

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repository struct{
	collection *mongo.Collection
}

func NewRepository(db *mongo.Database) *Repository{
	return &Repository{
		collection: db.Collection("users"),
	}
}

func (r *Repository) Create(ctx context.Context, user *User) error{
	ctx, cancel :=context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	result, err :=r.collection.InsertOne(ctx, user)
	if err!=nil{
		return err
	}
	user.ID=result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id primitive.ObjectID) (*User, error){
	ctx, cancel :=context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var user User
	err :=r.collection.FindOne(ctx, bson.M{"_id":id}).Decode(&user)
	if err!=nil{
		return nil, err
	}
	return &user, nil
}