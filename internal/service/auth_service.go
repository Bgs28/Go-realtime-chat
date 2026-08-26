package service

import (
	"errors"
	"go-realtime-chat/internal/model"
	"go-realtime-chat/internal/repository"
	"os"
	"time"

	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService{
	return &AuthService{userRepo: userRepo}
}

func (s *AuthService) Register(req *model.RegisterRequest) error{
	// check if username is already used
	existing, _ := s.userRepo.FindByUsername(req.Username)
	if existing != nil {
		return errors.New("Username already taken")
	}

	// hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil{
		return errors.New("failed to hash password")
	}

	user := &model.User{
		Username: req.Username,
		Password: string(hashed),
	}
	return s.userRepo.Save(user)
}

func (s *AuthService) Login(req *model.LoginRequest) (*model.LoginResponse, error){
	// find user by username
	user, err := s.userRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	// password verfication
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil{
		return nil, errors.New("invalid username or password")
	}

	// generate JWT Token
	token, err := generateToken(user.ID, user.Username)
	if err != nil{
		return nil, errors.New("failed to generate token")
	}

	return &model.LoginResponse{
		Token: token,
		UserID: user.ID,
		Username: user.Username,
	}, nil
}

func generateToken(userID int, username string) (string, error){
	claims := jwt.MapClaims{
		"user_id": userID,
		"username": username,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}