package repository

import (
	"database/sql"
	"time"

	"go-realtime-chat/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository{
	return &UserRepository{db: db}
}

func (r *UserRepository) Save(user *model.User) error {
	query := "INSERT INTO users (username, password, created_at) VALUES (?,?,?)"
	_, err := r.db.Exec(query, user.Username, user.Password, time.Now())
	return err
}

func (r *UserRepository) FindByUsername (username string) (*model.User, error) {
	query := "SELECT id, username, password, created_at FROM users WHERE username = ?"
	row := r.db.QueryRow(query, username)

	user := &model.User{}
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) FindAll(excludeID int) ([]*model.User, error){
	query := "SELECT id, username, created_at FROM users WHERE id != ?"
	rows, err := r.db.Query(query, excludeID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		user := &model.User{}
		err := rows.Scan(&user.ID, &user.Username, &user.CreatedAt)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, nil
}