package user

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"main/internal/db"
)

type Role string

const (
	RoleAdmin  Role = "admin"
	RoleArtist Role = "artist"
)

type User struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
	Role     Role   `json:"role"`
}

func generateUserID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func CreateUser(username, hashedPassword, role string) (*User, error) {
	if db.DB == nil {
		return nil, fmt.Errorf("db connection is not initialized")
	}

	var checkID string
	err := db.DB.QueryRow(`SELECT id FROM users WHERE username = ? LIMIT 1`, username).Scan(&checkID)
	if err == nil {
		return nil, fmt.Errorf("username already exists")
	}
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}

	id, err := generateUserID()
	if err != nil {
		return nil, err
	}

	query := `INSERT INTO users (id, username, password, role) VALUES (?, ?, ?, ?)`
	_, err = db.DB.Exec(query, id, username, hashedPassword, role)
	if err != nil {
		return nil, err
	}

	return &User{ID: id, Username: username, Password: hashedPassword, Role: Role(role)}, nil
}
