package service

import "PopQuizGame/data/model"

type GameService interface {
	CreateGame(quizId string) (*model.Game, error)
	GetGameByCode(code string) (*model.Game, error)
	JoinGame(gameCode string, playerName string) (*model.Player, error)
	SendNextQuestion(gameCode string) error
	SendQuestionWithTimer(gameCode string, question model.Question, timer int) error
	StartGame(gameCode string) error
}
