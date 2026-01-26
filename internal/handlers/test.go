package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Application represents an application
type Application struct {
	ID        uint   `json:"id"`
	UserID    uint   `json:"user_id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

// CreateApplicationRequest represents create request
type CreateApplicationRequest struct {
	UserID uint   `json:"user_id" binding:"required"`
	Name   string `json:"name" binding:"required"`
}

// GetApplications godoc
// @Summary Get all applications
// @Description Get a list of all applications with pagination
// @Tags applications
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Page size" default(10)
// @Success 200 {object} map[string]interface{} "List of applications"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /applications [get]
func GetApplications(c *gin.Context) {
	applications := []Application{
		{ID: 1, UserID: 1, Name: "App 1", CreatedAt: "2024-01-01"},
		{ID: 2, UserID: 1, Name: "App 2", CreatedAt: "2024-01-02"},
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  applications,
		"total": len(applications),
	})
}

// CreateApplication godoc
// @Summary Create a new application
// @Description Create a new application
// @Tags applications
// @Accept json
// @Produce json
// @Param application body CreateApplicationRequest true "Application data"
// @Success 201 {object} Application "Application created"
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 500 {object} map[string]interface{} "Server error"
// @Router /applications [post]
func CreateApplication(c *gin.Context) {
	var req CreateApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	app := Application{
		ID:     1,
		UserID: req.UserID,
		Name:   req.Name,
	}

	c.JSON(http.StatusCreated, app)
}

// GetApplication godoc
// @Summary Get an application by ID
// @Description Get a single application by its ID
// @Tags applications
// @Accept json
// @Produce json
// @Param id path int true "Application ID"
// @Success 200 {object} Application "Application details"
// @Failure 404 {object} map[string]interface{} "Application not found"
// @Router /applications/{id} [get]
func GetApplication(c *gin.Context) {
	app := Application{
		ID:        1,
		UserID:    1,
		Name:      "Sample App",
		CreatedAt: "2024-01-01",
	}

	c.JSON(http.StatusOK, app)
}

// UpdateApplication godoc
// @Summary Update an application
// @Description Update an existing application
// @Tags applications
// @Accept json
// @Produce json
// @Param id path int true "Application ID"
// @Param application body CreateApplicationRequest true "Updated application data"
// @Success 200 {object} Application "Application updated"
// @Failure 400 {object} map[string]interface{} "Invalid request"
// @Failure 404 {object} map[string]interface{} "Application not found"
// @Router /applications/{id} [put]
func UpdateApplication(c *gin.Context) {
	var req CreateApplicationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	app := Application{
		ID:     1,
		UserID: req.UserID,
		Name:   req.Name,
	}

	c.JSON(http.StatusOK, app)
}

// DeleteApplication godoc
// @Summary Delete an application
// @Description Delete an application by ID
// @Tags applications
// @Accept json
// @Produce json
// @Param id path int true "Application ID"
// @Success 204 "Application deleted"
// @Failure 404 {object} map[string]interface{} "Application not found"
// @Router /applications/{id} [delete]
func DeleteApplication(c *gin.Context) {
	c.Status(http.StatusNoContent)
}
