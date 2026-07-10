package websocket

import "sync"

type AnswerHub struct {
	mu      sync.Mutex
	answers map[string]map[string]string
}

func NewAnswerHub() *AnswerHub {
	return &AnswerHub{
		answers: make(map[string]map[string]string),
	}
}

func (answerHub *AnswerHub) SubmitAnswer(gameCode, playerId, answer string) {
	answerHub.mu.Lock()
	defer answerHub.mu.Unlock()

	if _, exists := answerHub.answers[gameCode]; !exists {
		answerHub.answers[gameCode] = make(map[string]string)
	}
	answerHub.answers[gameCode][playerId] = answer
}
func (answerHub *AnswerHub) GetAnswers(gameCode string) map[string]string {
	answerHub.mu.Lock()
	defer answerHub.mu.Unlock()
	answers := make(map[string]string)
	for key, value := range answerHub.answers[gameCode] {
		answers[key] = value
	}
	return answers

}
func (answerHub *AnswerHub) ClearAnswers(gameCode string) {
	answerHub.mu.Lock()
	defer answerHub.mu.Unlock()
	delete(answerHub.answers, gameCode)
}
