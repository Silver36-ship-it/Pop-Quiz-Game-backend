package service

import "PopQuizGame/data/model"

type QuizService interface {
	CreateQuiz(title string, questions []model.Question) (*model.Quiz, error)
	GetQuizById(id string) (*model.Quiz, error)
}
