package service

import (
	"PopQuizGame/data/model"
	"PopQuizGame/data/repository"
	"PopQuizGame/websocket"
	"errors"
	"log"
	"math/rand"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
)

type gameService struct {
	gameRepo  repository.GameRepository
	quizRepo  repository.QuizRepository
	answerHub *websocket.AnswerHub
	scoreHub  *websocket.ScoreHub
	gameHub   *websocket.GameHubManager
	mu        sync.Mutex
}

func NewGameService(gameRepo repository.GameRepository, quizRepo repository.QuizRepository, answerHub *websocket.AnswerHub, scoreHub *websocket.ScoreHub, gameHub *websocket.GameHubManager) GameService {
	return &gameService{
		gameRepo:  gameRepo,
		quizRepo:  quizRepo,
		answerHub: answerHub,
		scoreHub:  scoreHub,
		gameHub:   gameHub,
	}
}

func (service *gameService) CreateGame(quizId string) (*model.Game, error) {

	var gameCode string
	for {
		gameCode = GenerateGameCode(6)
		existingCode, _ := service.gameRepo.FindGameByCode(gameCode)
		if existingCode == nil {
			break
		}
	}
	game := &model.Game{
		ID:       strconv.FormatInt(time.Now().UnixNano(), 10),
		GameCode: gameCode,
		QuizId:   quizId,
		State:    model.WaitingForPlayers,
		Players:  make(map[string]*model.Player),
	}
	game.Players["HOST"] = &model.Player{Name: "HOST", IsHost: true}

	if err := service.gameRepo.Save(game); err != nil {
		return nil, err
	}
	return game, nil
}
func (service *gameService) GetGameByCode(code string) (*model.Game, error) {
	findPin, err := service.gameRepo.FindGameByCode(code)
	if err != nil {
		return nil, err
	}
	return findPin, nil
}

func GenerateGameCode(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"
	byteSaved := make([]byte, length)
	for index := range byteSaved {
		byteSaved[index] = charset[rand.Intn(len(charset))]
	}
	return string(byteSaved)
}

func (service *gameService) JoinGame(gameCode string, playerName string) (*model.Player, error) {
	service.mu.Lock()
	defer service.mu.Unlock()

	game, err := service.GetGameByCode(gameCode)
	if err != nil {
		return nil, err
	}
	if game.State == model.Finished {
		return nil, errors.New("game is no longer available")
	}
	if game.Players == nil {
		game.Players = make(map[string]*model.Player)
	}
	playerId := uuid.NewString()

	playerData := &model.Player{
		ID:   playerId,
		Name: playerName,
	}
	game.Players[playerId] = playerData

	updateSaved := service.gameRepo.UpdateGame(game)
	if updateSaved != nil {
		return nil, updateSaved
	}

	return playerData, nil

}

func (service *gameService) SendNextQuestion(gameCode string) error {
	service.mu.Lock()
	defer service.mu.Unlock()
	game, err := service.gameRepo.FindGameByCode(gameCode)
	if err != nil {
		return err
	}
	quiz, err := service.quizRepo.FindQuizById(game.QuizId)
	if err != nil {
		return err
	}
	index := game.CurrentQuestionIndex
	if index >= len(quiz.Questions) {
		return errors.New("no more questions available")
	}
	question := quiz.Questions[index]

	if err := service.SendQuestionWithTimer(gameCode, question, 10); err != nil {
		return err
	}
	game.CurrentQuestionIndex++
	return service.gameRepo.UpdateGame(game)
}

func (service *gameService) SendQuestionWithTimer(gameCode string, question model.Question, seconds int) error {
	if err := service.gameHub.PushQuestion(gameCode, question); err != nil {
		return err
	}
	service.answerHub.ClearAnswers(gameCode)

	go func() {
		time.Sleep(time.Duration(seconds) * time.Second)
		answers := service.answerHub.GetAnswers(gameCode)
		service.processAnswers(gameCode, question, answers)
		service.answerHub.ClearAnswers(gameCode)

		if err := service.SendNextQuestion(gameCode); err != nil {
			log.Printf("Game %s is over, %v:", gameCode, err)
			if gameOverErr := service.gameHub.PushGameOver(gameCode); gameOverErr != nil {
				log.Printf("Error sending GAME_OVER for game %s: %v", gameCode, gameOverErr)
			}
		}

	}()
	return nil
}
func (service *gameService) StartGame(gameCode string) error {
	service.mu.Lock()
	defer service.mu.Unlock()

	game, err := service.GetGameByCode(gameCode)
	if err != nil {
		return err
	}
	if game.State == model.Finished {
		return errors.New("game is no longer available")
	}
	game.State = model.Countdown

	if err := service.gameRepo.UpdateGame(game); err != nil {
		return err
	}
	if err := service.gameHub.PushGameStarted(gameCode, string(game.State)); err != nil {
		log.Printf("error pushing game started for (gamecode=%s): %v", gameCode, err)
	}
	go service.runCountdownAndStart(gameCode)
	return nil

}

func (service *gameService) runCountdownAndStart(gameCode string) {
	for index := 5; index > 0; index-- {
		_ = service.gameHub.PushCountdown(gameCode, index)
		time.Sleep(1 * time.Second)
	}
	if err := service.SendNextQuestion(gameCode); err != nil {
		log.Printf("error sending next question for (gamecode=%s): %v", gameCode, err)
	}
}

func (service *gameService) processAnswers(gameCode string, question model.Question, answers map[string]string) {
	results := make(map[string]bool)

	for playerID, answer := range answers {
		if playerID == "HOST" {
			results[playerID] = false
			continue
		}
		answerInInt, err := strconv.Atoi(answer)
		correct := false
		if err == nil {
			correct = answerInInt == question.CorrectOption
		}
		results[playerID] = correct
		if correct {
			service.scoreHub.AddPoint(gameCode, playerID)
		}
	}
	if err := service.gameHub.PushAnswerResults(gameCode, question.CorrectOption, results); err != nil {
		log.Printf("error pushing answer results for (gamecode=%s): %v", gameCode, err)
	}

	if err := service.gameHub.PushScores(gameCode, service.scoreHub.GetScores(gameCode)); err != nil {
		log.Printf("error pushing scores for (gamecode=%s): %v", gameCode, err)
	}
	leaderboard := service.sortLeaderboard(gameCode)
	if err := service.gameHub.PushLeaderboard(gameCode, leaderboard); err != nil {
		log.Printf("error pushing leaderboard for (gamecode=%s): %v", gameCode, err)
	}
}

func (service *gameService) sortLeaderboard(gameCode string) []model.LeaderboardEntry {
	scores := service.scoreHub.GetScores(gameCode)
	game, err := service.GetGameByCode(gameCode)
	if err != nil {
		log.Printf("Error finding game for leaderboard: %v", err)
		return []model.LeaderboardEntry{}
	}
	leaderboard := make([]model.LeaderboardEntry, 0)

	for playerID, player := range game.Players {
		if playerID == "HOST" {
			continue
		}
		currentScore := 0
		if validScore, ok := scores[playerID]; ok {
			currentScore = validScore
		}

		entry := model.LeaderboardEntry{
			PlayerId:   playerID,
			PlayerName: player.Name,
			Score:      currentScore,
		}
		leaderboard = append(leaderboard, entry)
	}
	sort.Slice(leaderboard, func(i, j int) bool {
		return leaderboard[i].Score > leaderboard[j].Score
	})
	return leaderboard
}
