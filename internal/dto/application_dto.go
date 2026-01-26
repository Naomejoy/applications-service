package dto

type CreateApplicationRequest struct {
	Name string `json:"name" binding:"required,min=3"`
}

type UpdateApplicationRequest struct {
	Name string `json:"name" binding:"required,min=3"`
}

type ApplicationResponse struct {
	ID        uint   `json:"id"`
	UserID    uint   `json:"userId"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
}
