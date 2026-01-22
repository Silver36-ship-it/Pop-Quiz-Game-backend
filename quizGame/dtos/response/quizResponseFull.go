package response

import "PopQuizGame/data/model"

type QuizResponseFull struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Questions []model.Question
}
