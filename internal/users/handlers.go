package users

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateUserHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"method": "Create User Handler",
	})
}

func ListUsersHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"method": "list users handler",
	})
}

func GetUserHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"method": "get users handler",
	})
}

func UpdateUserHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"method": "edit user handler",
	})
}

func DeleteUserHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"method": "delete user handler",
	})
}

func BulkCreateUsersHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"method": "Bulk create users handler",
	})
}

func BulkDeleteUsersHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"method": "Bulk delete users handler",
	})
}