package main

import (
	"database/sql"
	"fmt"
	"go-realtime-chat/internal/handler"
	"go-realtime-chat/internal/hub"
	"go-realtime-chat/internal/repository"
	"go-realtime-chat/internal/service"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func main() {
	// load .env
	if err := godotenv.Load(); err != nil{
		log.Fatal("Error Loading .env file")
	}

	// connect database
	db := initDB()
	defer db.Close()

	// repository layer
	userRepo := repository.NewUserRepository(db)
	msgRepo := repository.NewMessageRepository(db)	

	// Hub - run as goroutine
	chatHub := hub.NewHub(msgRepo)
	go chatHub.Run()

	// service layer
	authService := service.NewAuthService(userRepo)
	chatService := service.NewChatService(userRepo, msgRepo)

	// handler Layer
	AuthHandler := handler.NewAuthHandler(authService)
	chatHandler := handler.NewChatHandler(chatService, chatHub)

	// create mux
	mux := http.NewServeMux()

	// Routes - REST API	
	mux.HandleFunc("/register", AuthHandler.Register)
	mux.HandleFunc("/login", AuthHandler.Login)
	mux.HandleFunc("/messages", chatHandler.GetConversation)
	mux.HandleFunc("/users", chatHandler.GetUsers)

	// Route - websocket
	mux.HandleFunc("/ws", chatHandler.ServeWS)

	
	// start server
	port := os.Getenv("APP_PORT")

	
	fmt.Println("Server running on port", port)
	fmt.Println("Open http://localhost:"+ port + "in your browser")
	log.Fatal(http.ListenAndServe(":"+port, handler.CORSMiddleware(mux)))

}

func initDB() *sql.DB{
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("Database unreachable:", err)
	}

	fmt.Println("Database connected!")
	return db
}