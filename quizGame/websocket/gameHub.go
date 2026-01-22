package websocket

import (
	"PopQuizGame/data/model"
	"errors"
	"sync"

	"github.com/gorilla/websocket"
)

type GameHubManager struct {
	GameHubs map[string]*GameHub
	mu       sync.Mutex
}

type GameHub struct {
	Players map[string]*websocket.Conn
}

func NewGameHubManager() *GameHubManager {
	return &GameHubManager{
		GameHubs: make(map[string]*GameHub),
	}
}
func (hubManager *GameHubManager) GetOrCreateHub(gameCode string) *GameHub {
	hubManager.mu.Lock()
	defer hubManager.mu.Unlock()

	hub, exists := hubManager.GameHubs[gameCode]
	if !exists {
		hub = &GameHub{
			Players: make(map[string]*websocket.Conn),
		}
	}
	hubManager.GameHubs[gameCode] = hub
	return hub

}

func (hubManager *GameHubManager) PushQuestion(gameCode string, question model.Question) error {
	hub, exists := hubManager.GameHubs[gameCode]
	if !exists {
		return errors.New("no active players")
	}
	payload := map[string]interface{}{
		"type":     "QUESTION",
		"question": question,
	}
	var toRemove []string
	for playerID, conn := range hub.Players {
		if err := conn.WriteJSON(payload); err != nil {
			toRemove = append(toRemove, playerID)
		}
	}
	for _, playerID := range toRemove {
		delete(hub.Players, playerID)
	}
	return nil
}

func (hubManager *GameHubManager) PushAnswerResults(gameCode string, correctAnswer int, results map[string]bool) error {
	hub, exists := hubManager.GameHubs[gameCode]
	if !exists {
		return errors.New("no active players")
	}
	copyResults := make(map[string]bool)
	for key, value := range results {
		copyResults[key] = value
	}
	payload := map[string]interface{}{
		"type":          "ANSWER_RESULT",
		"correctAnswer": correctAnswer,
		"results":       copyResults,
	}
	var toRemove []string
	for playerID, conn := range hub.Players {
		if err := conn.WriteJSON(payload); err != nil {
			toRemove = append(toRemove, playerID)
		}
	}
	for _, playerID := range toRemove {
		delete(hub.Players, playerID)
	}
	return nil
}
func (hubManager *GameHubManager) PushScores(gameCode string, scores map[string]int) error {
	hub, exists := hubManager.GameHubs[gameCode]
	if !exists {
		return errors.New("no active players")
	}
	copyScores := make(map[string]int)
	for key, value := range scores {
		copyScores[key] = value
	}
	payload := map[string]interface{}{
		"type":   "SCORE_UPDATE",
		"scores": copyScores,
	}
	var toRemove []string
	for playerID, conn := range hub.Players {
		if err := conn.WriteJSON(payload); err != nil {
			toRemove = append(toRemove, playerID)
		}
	}
	for _, playerID := range toRemove {
		delete(hub.Players, playerID)
	}
	return nil
}
func (hubManager *GameHubManager) PushLeaderboard(gameCode string, leaderboard []model.LeaderboardEntry) error {
	hub, exists := hubManager.GameHubs[gameCode]
	if !exists {
		return errors.New("game hub not found")
	}
	payload := map[string]interface{}{
		"type":        "LEADERBOARD_UPDATE",
		"leaderboard": leaderboard,
	}
	var toRemove []string
	for playerID, conn := range hub.Players {
		if err := conn.WriteJSON(payload); err != nil {
			toRemove = append(toRemove, playerID)
		}
	}
	for _, playerID := range toRemove {
		delete(hub.Players, playerID)
	}
	return nil
}
func (hubManager *GameHubManager) PushGameStarted(gameCode string, state string) error {
	hub, exists := hubManager.GameHubs[gameCode]
	if !exists {
		return errors.New("no active players")
	}
	payload := map[string]interface{}{
		"type":     "GAME_STARTED",
		"gameCode": gameCode,
		"state":    state,
	}
	var toRemove []string
	for playerID, conn := range hub.Players {
		if err := conn.WriteJSON(payload); err != nil {
			toRemove = append(toRemove, playerID)
		}
	}
	for _, playerID := range toRemove {
		delete(hub.Players, playerID)
	}
	return nil
}
func (hubManager *GameHubManager) PushCountdown(gameCode string, seconds int) error {
	hub, exits := hubManager.GameHubs[gameCode]
	if !exits {
		return errors.New("no active players")
	}
	payload := map[string]interface{}{
		"type":    "COUNTDOWN",
		"seconds": seconds,
	}
	var toRemove []string
	for playerID, conn := range hub.Players {
		if err := conn.WriteJSON(payload); err != nil {
			toRemove = append(toRemove, playerID)
		}
	}
	for _, playerID := range toRemove {
		delete(hub.Players, playerID)
	}
	return nil
}
func (hubManager *GameHubManager) PushGameOver(gameCode string) error {
	hub, exists := hubManager.GameHubs[gameCode]
	if !exists {
		return errors.New("game not found ")
	}
	payload := map[string]interface{}{
		"type": "GAME_OVER",
	}
	var toRemove []string
	for playerID, conn := range hub.Players {
		if err := conn.WriteJSON(payload); err != nil {
			toRemove = append(toRemove, playerID)
		}
	}
	for _, playerID := range toRemove {
		delete(hub.Players, playerID)
	}
	return nil
}
