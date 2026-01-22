package model

type Question struct {
	ID            string   `bson:"_id,omitempty"`
	Text          string   `bson:"text"`
	Options       []string `bson:"options"`
	CorrectOption int      `bson:"correctOption"`
	TimeLimit     int      `bson:"timeLimit"`
}
