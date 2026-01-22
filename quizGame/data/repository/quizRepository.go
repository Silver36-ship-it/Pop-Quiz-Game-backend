package repository

import "PopQuizGame/data/model"

type QuizRepository interface {
	Save(quiz model.Quiz) error
	FindQuizById(id string) (*model.Quiz, error)
}
