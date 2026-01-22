package service

import (
	"PopQuizGame/data/model"
	"PopQuizGame/data/repository"
	"strconv"
	"time"
)

type quizService struct {
	repo repository.QuizRepository
}

func NewQuizService(repo repository.QuizRepository) QuizService {
	return &quizService{
		repo: repo,
	}
}

func (service *quizService) CreateQuiz(title string, questions []model.Question) (*model.Quiz, error) {
	quizData := model.Quiz{
		ID:        strconv.FormatInt(time.Now().UnixNano(), 10),
		Title:     title,
		Questions: questions,
		Message:   "Quiz Created Successfully",
	}
	err := service.repo.Save(quizData)
	if err != nil {
		return nil, err
	}
	return &quizData, nil

}
func (service *quizService) GetQuizById(id string) (*model.Quiz, error) {
	return service.repo.FindQuizById(id)
}
