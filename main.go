package main

import (
	"main/internal/album"
	"main/internal/auth"
	"main/internal/db"
	"main/internal/user"

	"github.com/gin-gonic/gin"
)

func main() {
	// NOTE: Homework 2: Connect to MySQL
	// DSN format: username:password@tcp(host:port)/dbname?parseTime=true
	// Thay username/password/host/dbname theo cấu hình của bạn.
	if err := db.Init("root:newpassword@tcp(127.0.0.1:3306)/musicdb?parseTime=true"); err != nil {
		panic(err)
	}
	defer db.Close()

	// NOTE: Homework 1
	router := gin.Default()

	router.POST("/login", user.LoginHandler)
	router.POST("/register", user.RegisterHandler)

	albumGroup := router.Group("/albums")
	albumGroup.Use(auth.AuthMiddleware())
	{
		albumGroup.GET("", album.GetAllAlbumsHandler)
		albumGroup.GET(":id", album.GetAlbumByIDHandler)
		albumGroup.POST("", auth.RequireAnyRole(string(user.RoleAdmin), string(user.RoleArtist)), album.CreateAlbumsHandler)
		albumGroup.PATCH(":id", album.UpdateAlbumHandler)
		albumGroup.DELETE(":id", auth.RequireRole(string(user.RoleAdmin)), album.DeleteAlbumHandler)
	}

	// NOTEL: Homework 2: Connect to MongoDB or MySQL

	router.Run(":9999")
}
