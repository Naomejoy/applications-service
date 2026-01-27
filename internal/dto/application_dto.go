package dto

type CreateApplicationRequest struct {
	UserID uint   `json:"user_id"`
	Name   string `json:"name"`
}

type UpdateApplicationRequest struct {
	Name string `json:"name"`
}

type ListApplicationRequest struct {
	UserID   uint   `json:"user_id"`
	Name     string `json:"name"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}
