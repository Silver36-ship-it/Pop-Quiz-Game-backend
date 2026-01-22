package model

import "time"

type Game struct {
	ID                   string
	GameCode             string `json:"gameCode" bson:"gameCode"`
	QuizId               string
	CurrentQuestionIndex int
	State                GameState
	Players              map[string]*Player
	StartedAt            time.Time
}
