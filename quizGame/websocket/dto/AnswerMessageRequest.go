package dto

type AnswerMessage struct {
	Type     string `json:"type"`
	GameCode string `json:"gameCode"`
	PlayerId string `json:"playerId"`
	Answer   string `json:"answer"`
}
