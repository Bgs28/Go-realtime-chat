package hub

import (
	"encoding/json"
	"go-realtime-chat/internal/model"
	"log"

	"github.com/gorilla/websocket"
)

//A client represent 1 user connected to Websocket
type Client struct{
	ID int 
	Username string
	Conn *websocket.Conn
	Send chan []byte
	Hub  *Hub
}

// ReadPump - goroutine that continously receives messages from the browser
func (c *Client) ReadPump(){
	defer func() {
		c.Hub.Unregister <- c
		c.Conn.Close()
	}()

	for {
		_, rawMsg, err := c.Conn.ReadMessage()
		if err != nil {
			log.Println("ReadPump error: ", err)
			break	
		}

		// parse JSON From browser
		var wsMsg model.WSMessage
		if err := json.Unmarshal(rawMsg, &wsMsg); err != nil{
			log.Println("JSON parse error: ", err)
			continue
		}

		wsMsg.SenderID = c.ID
		wsMsg.Username = c.Username

		// sent to Hub for Processing
		c.Hub.Broadcast <- &wsMsg
	}
}

// WritePump - goroutine that continously sent messages to browser

func (c *Client) WritePump(){
	defer c.Conn.Close()


	for {
		msg, ok := <- c.Send
		if !ok {
			// channel closed, connection ended
			c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
			return 
		}

		if err := c.Conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Println("WritePump error: ", err)
			return
		}
	}

}