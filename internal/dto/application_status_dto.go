package dto

type CreateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type ApplicationStatusResponse struct {
	ID        uint   `json:"id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}
