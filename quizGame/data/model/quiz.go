package model

import "time"

type Quiz struct {
	ID        string     ` bson:"_id,omitempty" json:"id"`
	Title     string     `bson:"title" json:"title"`
	Questions []Question `bson:"questions" json:"questions"`
	Message   string
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
}
