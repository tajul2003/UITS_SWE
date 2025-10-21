package handlers

import (
	"context"
	"net/http"
	"time"
	"uits_swe/internal/database"
	"uits_swe/internal/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func CreateBlog(c *gin.Context) {
	// Middleware theke set kora "userID"-ti context theke nin.
	authorizedUserID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID not found in context. Middleware might have failed."})
		return
	}

	var blogInput struct {
		Title       string `json:"title" binding:"required"`
		Description string `json:"description" binding:"required"`
	}

	if err := c.ShouldBindJSON(&blogInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newBlog := models.Blog{
		ID:          primitive.NewObjectID(),
		Title:       blogInput.Title,
		Description: blogInput.Description,
		UserID:      authorizedUserID.(string), // Context theke paoya ID bebohar korun
	}

	blogCollection := database.GetCollection("blogs")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := blogCollection.InsertOne(ctx, newBlog)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create blog post"})
		return
	}

	response := BlogResponse{
		ID:          newBlog.ID.Hex(),
		Title:       newBlog.Title,
		Description: newBlog.Description,
		UserID:      newBlog.UserID,
	}
	c.JSON(http.StatusCreated, response)
}
