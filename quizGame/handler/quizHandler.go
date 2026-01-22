package handler

import (
	"PopQuizGame/data/model"
	"PopQuizGame/dtos/response"
	"PopQuizGame/service"
	"encoding/json"
	"net/http"
)

type QuizHandler struct {
	service service.QuizService
}

func NewQuizHandler(service service.QuizService) *QuizHandler {
	return &QuizHandler{
		service: service,
	}
}

func (handler *QuizHandler) CreateQuiz(write http.ResponseWriter, request *http.Request) {
	var quizRequest struct {
		Title     string           `json:"title"`
		Questions []model.Question `json:"questions"`
	}
	if err := json.NewDecoder(request.Body).Decode(&quizRequest); err != nil {
		http.Error(write, "Invalid request", http.StatusBadRequest)
		return
	}
	getQuiz, err := handler.service.CreateQuiz(quizRequest.Title, quizRequest.Questions)
	if err != nil {
		http.Error(write, err.Error(), http.StatusInternalServerError)
		return
	}
	quizResponse := response.QuizResponse{
		ID:      getQuiz.ID,
		Title:   getQuiz.Title,
		Message: getQuiz.Message,
	}
	write.WriteHeader(http.StatusCreated)
	json.NewEncoder(write).Encode(quizResponse)
}

func (handler *QuizHandler) GetQuizById(write http.ResponseWriter, request *http.Request) {
	var idRequest struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(request.Body).Decode(&idRequest); err != nil {
		http.Error(write, "Invalid request", http.StatusBadRequest)
		return
	}
	quiz, err := handler.service.GetQuizById(idRequest.ID)
	if err != nil {
		http.Error(write, "Failed to get quiz", http.StatusInternalServerError)
		return
	}
	quizResponse := response.QuizResponseFull{
		ID:        quiz.ID,
		Title:     quiz.Title,
		Questions: quiz.Questions,
	}
	json.NewEncoder(write).Encode(quizResponse)
}
