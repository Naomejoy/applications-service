package dto

type CreateFileTypeRequest struct {
	Name string `json:"name" binding:"required"`
}

type ApplicationFileTypeResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
