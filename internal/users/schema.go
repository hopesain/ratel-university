package users

type User struct {
	ID           int    `json:"id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	Password     string `json:"-"`
	MobileNumber string `json:"mobile_number"`
	IsActive     bool   `json:"is_active"`
	LastLoginAt  string `json:"last_login_at"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
	DeletedAt    string `json:"deleted_at"`
}

type CreateUserRequest struct{}

type CreateUserResponse struct{}

type ListUsersResponse struct {
	Success          bool   `json:"success"`
	Status           int    `json:"status"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
	Data             []User `json:"data"`
}

type GetUserResponse struct {
	Success          bool   `json:"success"`
	Status           int    `json:"status"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
	Data             User   `json:"data"`
}

type UpdateUserRequest struct{}

type UpdateUserResponse struct{}

type DeleteUserResponse struct {
	Success          bool   `json:"success"`
	Status           int    `json:"status"`
	Message          string `json:"message"`
	DeveloperMessage string `json:"developer_message"`
}

// Bulk Actions are on hold.
type BulkCreateUsersRequest struct{}

type BulkCreateUsersResponse struct{}

type BulkDeleteUsersRequest struct{}

type BulkDeleteUsersResponse struct{}
