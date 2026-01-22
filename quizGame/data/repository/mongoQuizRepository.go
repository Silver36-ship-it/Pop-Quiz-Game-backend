package repository

import (
	"PopQuizGame/data/model"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoQuizRepository struct {
	collection *mongo.Collection
}

func NewMongoQuizRepository(db *mongo.Database) QuizRepository {
	return &MongoQuizRepository{
		collection: db.Collection("quizzes"),
	}
}
func (repo *MongoQuizRepository) Save(quiz model.Quiz) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := repo.collection.InsertOne(ctx, quiz)
	return err

}
func (repo *MongoQuizRepository) FindQuizById(id string) (*model.Quiz, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	QuizData := &model.Quiz{}

	foundQuiz := repo.collection.FindOne(ctx, bson.M{"_id": id})
	err := foundQuiz.Decode(QuizData)
	if err != nil {
		return nil, err
	}
	return QuizData, nil
}
