package model

type LeaderboardEntry struct {
	PlayerId   string `json:"playerId"`
	PlayerName string `json:"playerName"`
	Score      int    `json:"score"`
}
