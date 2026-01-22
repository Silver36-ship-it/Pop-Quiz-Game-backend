package repository

import "PopQuizGame/data/model"

type GameRepository interface {
	Save(game *model.Game) error
	FindGameByCode(code string) (*model.Game, error)
	UpdateGame(game *model.Game) error
}
