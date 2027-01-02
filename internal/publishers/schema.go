package publishers

type Publisher struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	City      string `json:"city"`
	Country   string `json:"country"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type CreatePublisherRequest struct {
	Name    string `json:"name" binding:"required"`
	City    string `json:"city" binding:"required"`
	Country string `json:"country" binding:"required"`
}

type CreatePublisherResponse struct {
	Success          bool      `json:"success"`
	Message          string    `json:"message"`
	DeveloperMessage string    `json:"developer_message"`
	Data             Publisher `json:"data"`
}

type ListPublishersResponse struct {
	Success          bool        `json:"success"`
	Message          string      `json:"message"`
	DeveloperMessage string      `json:"developer_message"`
	Data             []Publisher `json:"data"`
}

type GetPublisherResponse struct {
	Success          bool      `json:"success"`
	Message          string    `json:"message"`
	DeveloperMessage string    `json:"developer_message"`
	Data             Publisher `json:"data"`
}
