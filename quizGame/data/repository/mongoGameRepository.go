package repository

import (
	"PopQuizGame/data/model"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoGameRepository struct {
	collection *mongo.Collection
}

func NewMongoRepository(db *mongo.Database) GameRepository {
	return &MongoGameRepository{
		collection: db.Collection("games"),
	}
}

func (repo *MongoGameRepository) Save(game *model.Game) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := repo.collection.InsertOne(ctx, game)
	return err
}

func (repo *MongoGameRepository) FindGameByCode(code string) (*model.Game, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	GameData := &model.Game{}

	foundGame := repo.collection.FindOne(ctx, bson.M{"gameCode": code})
	err := foundGame.Decode(GameData)
	if err != nil {
		return nil, err
	}
	return GameData, nil

}

func (repo *MongoGameRepository) UpdateGame(game *model.Game) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := repo.collection.UpdateOne(ctx, bson.M{"gameCode": game.GameCode}, bson.M{"$set": game})
	return err
}
