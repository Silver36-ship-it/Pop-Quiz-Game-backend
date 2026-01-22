package response

import "PopQuizGame/data/model"

type GameResponse struct {
	GameCode string
	QuizId   string
	Players  map[string]*model.Player
	State    model.GameState
}
