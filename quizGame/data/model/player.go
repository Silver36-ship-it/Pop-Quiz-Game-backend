package model

type Player struct {
	ID       string
	Name     string `json:"name" bson:"name"`
	IsHost   bool   `bson:"isHost" json:"isHost"`
	Score    int
	Answered bool
}
