package hub

import (
	"encoding/json"
	"go-realtime-chat/internal/model"
	"go-realtime-chat/internal/repository"
	"log"
)

// The Hub is control center for all Websocket connections
type Hub struct{
	Clients map[int]*Client		//all online client, key = userID
	Register chan *Client		//channel for new client connected
	Unregister chan *Client		//channel for disconnected client
	Broadcast chan *model.WSMessage		//channel for message that needs to be passed on
	msgRepo *repository.MessageRepository
}

func NewHub(msgRepo *repository.MessageRepository) *Hub{
	return &Hub{
		Clients: make(map[int]*Client),
		Register: make(chan *Client),
		Unregister: make(chan *Client),
		Broadcast: make(chan *model.WSMessage),
		msgRepo: msgRepo,
	}
}

// Run - heart of the hub, running continously as a goroutine
func (h *Hub) Run(){
	for{
		select{

			// a new client connected
		case client := <- h.Register:
			h.Clients[client.ID] = client
			log.Printf("User %s Connected, Total Online: %d", client.Username, len(h.Clients))

		// for disconnected client
		case client := <- h.Unregister:
			if _, ok := h.Clients[client.ID]; ok{
				delete(h.Clients, client.ID)
				close(client.Send)
				log.Printf("User %s disconnected. Total online: %d", client.Username, len(h.Clients))
			}

			// new message that needs to be passed on
		case wsMsg := <- h.Broadcast:
			// save messsage to the database
			msg := &model.Message{
				SenderID: wsMsg.SenderID,
				ReceiverID: wsMsg.ReceiverID,
				Content: wsMsg.Content,
			}
			if err := h.msgRepo.Save(msg); err != nil{
				log.Println("Failed to save message: ", err)
			}

			// encode message to JSON
			data, err := json.Marshal(wsMsg)
			if err != nil {
				log.Println("Failed to marshal message: ", err)
				continue
			}

			// sent to receiver if online
			if receiver, ok := h.Clients[wsMsg.ReceiverID]; ok {
				receiver.Send <- data
			}

			// send back to sender as confirmation
			if sender, ok := h.Clients[wsMsg.SenderID]; ok {
				sender.Send <- data
			}
		}
	}
}