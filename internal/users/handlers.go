package users

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Standard Responses
// FOR SUCCESS
// success: true
// status: 200 or 201
// message: "resource retrieved or run successfully"
// developer_message: "detailed summary success message to the developer"
// data: {} "The actual data"
// 
// FOR ERRORS
// success: false
// status: error codes
// message: "failed to retrieve or run a resource"
// developer_message: "detailed summary error message to the developer"
// error: {}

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
	id := ctx.Param("id")
	message := "Get user with ID: " + id
	ctx.String(http.StatusOK, message)
}

func UpdateUserHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	message := "Update user with ID: " + id
	ctx.String(http.StatusOK, message)
}

func DeleteUserHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	message := "Delete user with ID: " + id
	ctx.String(http.StatusOK, message)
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
