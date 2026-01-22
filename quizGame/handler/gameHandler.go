package handler

import (
	"PopQuizGame/data/model"
	"PopQuizGame/dtos/response"
	"PopQuizGame/service"
	"encoding/json"
	"log"
	"net/http"
)

type GameHandler struct {
	service service.GameService
}

func NewGameHandler(service service.GameService) *GameHandler {
	return &GameHandler{
		service: service,
	}
}

func (handler *GameHandler) CreateGame(write http.ResponseWriter, request *http.Request) {
	var gameRequest struct {
		QuizId string `json:"quizId"`
	}
	if err := json.NewDecoder(request.Body).Decode(&gameRequest); err != nil {
		http.Error(write, "Invalid request", http.StatusBadRequest)
		return
	}
	game, err := handler.service.CreateGame(gameRequest.QuizId)
	if err != nil {
		http.Error(write, "Failed to get game", http.StatusInternalServerError)
		return
	}
	gameResponse := response.GameResponse{
		GameCode: game.GameCode,
		QuizId:   game.QuizId,
		State:    game.State,
		Players:  game.Players,
	}

	write.WriteHeader(http.StatusCreated)
	json.NewEncoder(write).Encode(gameResponse)
}

func (handler *GameHandler) GetGameByCode(write http.ResponseWriter, request *http.Request) {
	gameCode := request.URL.Query().Get("gameCode")
	if gameCode == "" {
		http.Error(write, "gameCode is required", http.StatusBadRequest)
		return
	}

	game, err := handler.service.GetGameByCode(gameCode)
	if err != nil {
		http.Error(write, "game not found", http.StatusBadRequest)
		return
	}
	write.WriteHeader(http.StatusOK)
	json.NewEncoder(write).Encode(game)
}

func (handler *GameHandler) JoinGame(write http.ResponseWriter, request *http.Request) {
	var joinRequest struct {
		GameCode   string `json:"gameCode"`
		PlayerName string `json:"playerName"`
	}
	if err := json.NewDecoder(request.Body).Decode(&joinRequest); err != nil {
		http.Error(write, "Invalid request", http.StatusBadRequest)
		return
	}
	player, err := handler.service.JoinGame(joinRequest.GameCode, joinRequest.PlayerName)
	if err != nil {
		http.Error(write, err.Error(), http.StatusBadRequest)
		return
	}

	write.WriteHeader(http.StatusCreated)
	json.NewEncoder(write).Encode(map[string]interface{}{
		"playerId": player.ID,
	})
	log.Println("JoinGame request:", joinRequest)

}

func (handler *GameHandler) NextQuestionHandler(write http.ResponseWriter, request *http.Request) {
	gameCode := request.URL.Query().Get("gameCode")
	if gameCode == "" {
		http.Error(write, "missing gameCode", http.StatusBadRequest)
		return
	}
	if err := handler.service.SendNextQuestion(gameCode); err != nil {
		http.Error(write, err.Error(), http.StatusInternalServerError)
		return
	}
	write.WriteHeader(http.StatusOK)
}
func (handler *GameHandler) StartGame(write http.ResponseWriter, request *http.Request) {
	var startRequest struct {
		GameCode string `json:"gameCode"`
	}
	if err := json.NewDecoder(request.Body).Decode(&startRequest); err != nil {
		http.Error(write, "Invalid request", http.StatusBadRequest)
		return
	}
	if startRequest.GameCode == "" {
		http.Error(write, "Game code required", http.StatusBadRequest)
		return
	}
	if err := handler.service.StartGame(startRequest.GameCode); err != nil {
		http.Error(write, "Something went wrong", http.StatusInternalServerError)
		return
	}
	gameResponse := &response.StartGameReponse{
		GameCode: startRequest.GameCode,
		State:    string(model.Countdown),
	}

	json.NewEncoder(write).Encode(gameResponse)
}
