package main

import (
	"PopQuizGame/data/repository"
	"PopQuizGame/database"
	"PopQuizGame/handler"
	"PopQuizGame/service"
	appws "PopQuizGame/websocket"
	"context"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func enableCORS(next http.Handler) http.Handler {
	frontendURL := os.Getenv("FRONTEND_ORIGIN")
	return http.HandlerFunc(func(write http.ResponseWriter, read *http.Request) {
		write.Header().Set("Access-Control-Allow-Origin", frontendURL)
		write.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		write.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		write.Header().Set("Access-Control-Allow-Credentials", "true")

		if read.Method == http.MethodOptions {
			write.WriteHeader(http.StatusOK)
			return

		}

		next.ServeHTTP(write, read)
	})
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found!")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	client, db, err := database.ConnectMongo()
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	mongoGameRepo := repository.NewMongoRepository(db)
	mongoQuizRepo := repository.NewMongoQuizRepository(db)

	answerHub := appws.NewAnswerHub()
	scoreHub := appws.NewScoreHub()
	gameHubManager := appws.NewGameHubManager()

	gameService := service.NewGameService(mongoGameRepo, mongoQuizRepo, answerHub, scoreHub, gameHubManager)
	quizService := service.NewQuizService(mongoQuizRepo)

	gameHandler := handler.NewGameHandler(gameService)
	quizHandler := handler.NewQuizHandler(quizService)

	websocketHandler := handler.NewWebSocketHandler(gameHubManager, gameService, answerHub)

	router := mux.NewRouter()

	router.HandleFunc("/quiz", quizHandler.CreateQuiz).Methods("POST")
	router.HandleFunc("/game", gameHandler.CreateGame).Methods("POST")
	router.HandleFunc("/game/next-question", gameHandler.NextQuestionHandler).Methods("POST")
	router.HandleFunc("/game/exists", gameHandler.GetGameByCode).Methods("GET")
	router.HandleFunc("/game/join", gameHandler.JoinGame).Methods("POST")
	router.HandleFunc("/game/start", gameHandler.StartGame).Methods("POST")

	router.HandleFunc("/ws/join", websocketHandler.JoinGameSocket)

	log.Println("Server started on my fuckinn port 8080")
	log.Fatal(http.ListenAndServe(":8080", enableCORS(router)))

}
