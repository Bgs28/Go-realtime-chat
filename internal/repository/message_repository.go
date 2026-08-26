package repository

import (
	"database/sql"
	"go-realtime-chat/internal/model"
	"time"
)

type MessageRepository struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) *MessageRepository{
	return &MessageRepository{db: db}
}

func (r *MessageRepository) Save(msg *model.Message) error{
	query := "INSERT INTO messages (sender_id, receiver_id, content, created_at) VALUES (?,?,?,?)"
	_, err := r.db.Exec(query, msg.SenderID, msg.ReceiverID, msg.Content, time.Now())
	return err
}

func(r *MessageRepository) FindConversation(UserA, UserB int) ([]*model.Message, error){
	query := `
		SELECT id, sender_id, receiver_id, content, created_at FROM messages
		WHERE (sender_id = ? AND receiver_id = ?)
			OR (sender_id = ? AND receiver_id = ?)
		ORDER BY created_at ASC
		LIMIT 50
	`

	rows, err := r.db.Query(query, UserA, UserB, UserB, UserA)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var messages []*model.Message
	for rows.Next() {
		msg := &model.Message{}
		err := rows.Scan(&msg.ID, &msg.SenderID, &msg.ReceiverID, &msg.Content, &msg.CreatedAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}