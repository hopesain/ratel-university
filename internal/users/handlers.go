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
type Error struct {
	Success          bool   `json:"success"`
	Code             string `json:"code"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
}

func CreateUserHandler(ctx *gin.Context) {
	var postRequest CreateUserRequest

	if err := ctx.ShouldBindJSON(&postRequest); err != nil {
		developerMessage := err.Error()
		ctx.JSON(http.StatusBadRequest, Error{
			Success:          false,
			Code:             "BAD_REQUEST",
			Message:          "invalid request",
			DeveloperMessage: developerMessage,
		})
		return
	}

	response := CreateUserService(postRequest)

	ctx.JSON(http.StatusCreated, response)

}

func ListUsersHandler(ctx *gin.Context) {
	response := ListUsersService()
	ctx.JSON(http.StatusOK, response)
}

func GetUserHandler(ctx *gin.Context) {
	response := GetUserService()
	ctx.JSON(http.StatusOK, response)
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
