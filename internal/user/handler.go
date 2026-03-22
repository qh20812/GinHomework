package user

import (
	"fmt"
	"main/internal/auth"
	"main/internal/db"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func GetUserByUsername(username string) (*User, error) {
	if db.DB == nil {
		return nil, fmt.Errorf("db connection is not initialized")
	}

	var u User
	query := `SELECT id, username, password, role FROM users WHERE username = ? LIMIT 1`
	err := db.DB.QueryRow(query, username).Scan(&u.ID, &u.Username, &u.Password, &u.Role)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func Authenticate(username, password string) (*User, error) {
	u, err := GetUserByUsername(username)
	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	if err != nil {
		return nil, err
	}

	return u, nil
}

func LoginHandler(ctx *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := ctx.BindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "invalid payload"})
		return
	}

	u, err := Authenticate(req.Username, req.Password)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"msg": "invalid credentials"})
		return
	}

	token, err := auth.GenerateToken(u.ID, u.Username, string(u.Role))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "token generation failed"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}

func RegisterHandler(ctx *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "invalid payload"})
		return
	}

	if req.Username == "" || req.Password == "" || req.Role == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "username, password, role are required"})
		return
	}

	if req.Role != string(RoleAdmin) && req.Role != string(RoleArtist) {
		ctx.JSON(http.StatusBadRequest, gin.H{"msg": "role must be admin or artist"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "failed to hash password"})
		return
	}

	user, err := CreateUser(req.Username, string(hash), req.Role)
	if err != nil {
		if err.Error() == "username already exists" {
			ctx.JSON(http.StatusConflict, gin.H{"msg": "username already exists"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg": "failed to create user"})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{"id": user.ID, "username": user.Username, "role": user.Role})
}
