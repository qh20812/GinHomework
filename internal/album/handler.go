package album

import (
	"fmt"
	"main/internal/auth"
	"main/internal/user"
	"net/http"

	"github.com/gin-gonic/gin"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

var lastID = 0

func GenerateAlbumID() string {
	lastID++
	return fmt.Sprintf("%d", lastID)
}

func EnsureAlbumOwner(ctx *gin.Context, albumOwnerID string) bool {
	role := auth.GetRole(ctx)
	userID := auth.GetUserID(ctx)

	if userID == "" {
		return false
	}

	if role == string(user.RoleAdmin) {
		return true
	}
	return userID == albumOwnerID
}

func DeleteAlbumHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	if id == "" {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"msg": "id is required"})
		return
	}

	currentUserID := auth.GetUserID(ctx)
	if currentUserID == "" {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "Unauthorized"})
		return
	}

	existingAlbum, err := GetOne(id)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"msg": "Album not found"})
		return
	}

	if !EnsureAlbumOwner(ctx, existingAlbum.OwnerID) {
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "Forbidden"})
		return
	}

	deleted, err := DeleteOne(id)
	if err != nil || !deleted {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"msg": "Delete failed"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"msg": "Album deleted"})
}

func GetAllAlbumsHandler(ctx *gin.Context) {
	albums, err := GetAll()
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"msg": "Cannot fetch albums"})
		return
	}
	if len(albums) == 0 {
		ctx.JSON(http.StatusNotFound, gin.H{"msg": "No albums found"})
		return
	}
	ctx.JSON(http.StatusOK, albums)
}

func GetAlbumByIDHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	album, err := GetOne(id)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"msg": "Album not found"})
		return
	}

	if !EnsureAlbumOwner(ctx, album.OwnerID) {
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "Forbidden"})
		return
	}

	ctx.JSON(http.StatusOK, album)
}

func CreateAlbumsHandler(ctx *gin.Context) {
	var newAlbum album
	if err := ctx.ShouldBindJSON(&newAlbum); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"msg": "Invalid request body"})
		return
	}

	currentUserID := auth.GetUserID(ctx)
	if currentUserID == "" {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "Unauthorized"})
		return
	}

	newAlbum.ID = GenerateAlbumID()
	newAlbum.OwnerID = currentUserID
	if err := CreateOne(newAlbum); err != nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"msg": "Create failed"})
		return
	}
	ctx.JSON(http.StatusCreated, newAlbum)
}

func UpdateAlbumHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	var update albumForPatch
	if err := ctx.ShouldBindJSON(&update); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"msg": "Invalid request body"})
		return
	}

	existingAlbum, err := GetOne(id)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusNotFound, gin.H{"msg": "Album not found"})
		return
	}

	if !EnsureAlbumOwner(ctx, existingAlbum.OwnerID) {
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "Forbidden"})
		return
	}

	updatedAlbum, err := UpdatePatchOne(id, update)
	if err != nil || updatedAlbum == nil {
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"msg": "Update failed"})
		return
	}

	ctx.JSON(http.StatusOK, updatedAlbum)

}