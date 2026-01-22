package handler

import (
	"PopQuizGame/service"
	"PopQuizGame/websocket/dto"
	"log"
	"net/http"

	appws "PopQuizGame/websocket"

	"github.com/gorilla/websocket"
)

type WebSocketHandler struct {
	GameHubManager *appws.GameHubManager
	GameService    service.GameService
	AnswerHub      *appws.AnswerHub
}

func NewWebSocketHandler(gameHubManager *appws.GameHubManager, gameService service.GameService, answerHub *appws.AnswerHub) *WebSocketHandler {
	return &WebSocketHandler{
		GameHubManager: gameHubManager,
		GameService:    gameService,
		AnswerHub:      answerHub,
	}
}

func (handler *WebSocketHandler) JoinGameSocket(write http.ResponseWriter, request *http.Request) {
	gameCode := request.URL.Query().Get("gameCode")
	playerId := request.URL.Query().Get("playerId")

	if gameCode == "" || playerId == "" {
		http.Error(write, "missing gameCode or player", http.StatusBadRequest)
		return
	}
	game, err := handler.GameService.GetGameByCode(gameCode)
	if err != nil {
		http.Error(write, "game not found", http.StatusNotFound)
		return
	}
	if _, exists := game.Players[playerId]; !exists {
		http.Error(write, "player not registered", http.StatusUnauthorized)
	}
	conn, err := appws.Upgrader.Upgrade(write, request, nil)
	if err != nil {
		return
	}
	hub := handler.GameHubManager.GetOrCreateHub(gameCode)
	hub.Players[playerId] = conn

	go HandlePlayerMessages(conn, handler.AnswerHub)

	log.Println("Player joined game: ", playerId, gameCode)

}

func HandlePlayerMessages(conn *websocket.Conn, answerHub *appws.AnswerHub) {
	defer conn.Close()

	for {
		var message dto.AnswerMessage
		if err := conn.ReadJSON(&message); err != nil {
			log.Printf("Error reading json message : %v", err)
			return
		}
		if message.Type == "ANSWER" {
			answerHub.SubmitAnswer(message.GameCode, message.PlayerId, message.Answer)
		}
	}

}
