package model

import "time"

// User
type User struct{
	ID int `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

//Auth 
type RegisterRequest struct{
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string `json:"token"`
	UserID int `json:"user_id"`
	Username string `json:"username"`
}

// Message
type Message struct {
	ID int `json:"id"`
	SenderID int `json:"sender_id"`
	ReceiverID int `json:"receiver_id"`
	Content string `json:"content"`
	CreatedAt time.Time `json:"created-at"`
}

//Websocket Payload - message format that sent via websocket
type WSMessage struct{
	Type string `json:"type"`  //"message", "error", "info"
	SenderID int `json:"sender_id"`
	ReceiverID int `json:"receiver_id"`
	Content string `json:"content"`
	Username string `json:"username"`
}