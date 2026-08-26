package handler

import (
	"go-realtime-chat/internal/hub"
	"go-realtime-chat/internal/service"
	"net/http"
	"os"
	"strconv"

	"github.com/golang-jwt/jwt"
	"github.com/gorilla/websocket"
)

type ChatHandler struct {
	chatService *service.ChatService
	hub *hub.Hub
}

func NewChatHandler (chatService *service.ChatService, hub *hub.Hub) *ChatHandler{
	return &ChatHandler{chatService: chatService, hub: hub}
}

// upgrader change standard HTTP connection to a websocket
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool{
		return true // allow all origin to development
	},
}

// parseToken - helper to read JWT from query parameter
func parseToken(tokenStr string)(int, string, error){
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error){
		return []byte(os.Getenv("JWT_SECRET")), nil
	})
	if err != nil || !token.Valid{
		return 0, "", nil
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, "", nil
	}

	userID := int(claims["user_id"].(float64))
	username := claims["username"].(string)

	return userID, username, nil
}

func (h *ChatHandler) ServeWS(w http.ResponseWriter, r *http.Request){
	// retrieve the token from the query parameter
	tokenStr := r.URL.Query().Get("token")
	if tokenStr == "" {
		writeError(w, http.StatusUnauthorized, "token is required")
		return
	}

	// token Validation
	userID, username, err := parseToken(tokenStr)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	// upgrade coonection from HTTP to websocket
	conn, err := upgrader.Upgrade(w,r,nil)
	if err != nil{
		writeError(w, http.StatusInternalServerError, "failed to upgrade connection")
		return
	}

	// create new client and register it with hub
	client := &hub.Client{
		ID: userID,
		Username: username,
		Conn: conn,
		Send: make(chan []byte, 256),
		Hub: h.hub,
	}

	h.hub.Register <- client

	// run readpump ang writepump together
	go client.ReadPump()
	go client.WritePump()
}

func (h *ChatHandler) GetUsers(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet{
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	// Get a token from header authorization
	tokenStr := r.Header.Get("Authorization")
	if tokenStr == ""{
		writeError(w, http.StatusUnauthorized, "token is required")
		return
	}

	userID, _, err := parseToken(tokenStr)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	users, err := h.chatService.GetUsers(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func (h *ChatHandler) GetConversation(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet{
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	tokenStr := r.Header.Get("Authorization")
	if tokenStr == "" {
		writeError(w, http.StatusUnauthorized, "token is required")
		return
	}

	userID, _, err := parseToken(tokenStr)
	if err != nil{
		writeError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	// get receiver ID from query parameter : /messages?with=2
	withStr := r.URL.Query().Get("with")
	if withStr == "" {
		writeError(w, http.StatusBadRequest, "with parameter is required")
		return
	}

	receiverID, err := strconv.Atoi(withStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	messages, err := h.chatService.GetConversation(userID, receiverID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, messages)
}