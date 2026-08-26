package service

import (
	"errors"
	"go-realtime-chat/internal/model"
	"go-realtime-chat/internal/repository"
)

type ChatService struct {
	userRepo *repository.UserRepository
	msgRepo *repository.MessageRepository
}

func NewChatService (userRepo *repository.UserRepository, msgRepo *repository.MessageRepository) *ChatService{
	return &ChatService{
		userRepo: userRepo,
		msgRepo: msgRepo,
	}
}

func (s *ChatService) GetUsers(excludeID int) ([]*model.User, error){
	users, err := s.userRepo.FindAll(excludeID)
	if err != nil {
		return nil, errors.New("Failed to fetch users")
	}

	return users, nil
}

func (s *ChatService) GetConversation(userA, userB int) ([]*model.Message, error){
	messages, err := s.msgRepo.FindConversation(userA, userB)
	if err != nil {
		return nil, errors.New("Failed to fetch Conversation")
	}

	return messages, nil
}