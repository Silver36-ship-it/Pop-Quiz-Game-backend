package model

type GameState string

const (
	WaitingForPlayers GameState = "WAITING"
	Countdown         GameState = "COUNTDOWN"
	InProgress        GameState = "IN_PROGRESS"
	Finished          GameState = "FINISHED"
)
