package websocket

import (
	"sync"
)

type ScoreHub struct {
	mu     sync.Mutex
	scores map[string]map[string]int
}

func NewScoreHub() *ScoreHub {
	return &ScoreHub{
		scores: make(map[string]map[string]int),
	}
}
func (scoreHub *ScoreHub) AddPoint(gameCode string, playerId string) {
	scoreHub.mu.Lock()
	defer scoreHub.mu.Unlock()

	if _, exists := scoreHub.scores[gameCode]; !exists {
		scoreHub.scores[gameCode] = make(map[string]int)
	}
	gameScores := scoreHub.scores[gameCode]
	gameScores[playerId] = gameScores[playerId] + 1

}
func (scoreHub *ScoreHub) GetScores(gameCode string) map[string]int {
	scoreHub.mu.Lock()
	defer scoreHub.mu.Unlock()

	scores := make(map[string]int)
	for key, value := range scoreHub.scores[gameCode] {
		scores[key] = value
	}
	return scores
}
