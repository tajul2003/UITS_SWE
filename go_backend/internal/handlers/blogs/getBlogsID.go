package handlers

import (
	"context"
	"net/http"
	"time"
	"uits_swe/internal/database"
	"uits_swe/internal/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetBlogByID(c *gin.Context) {
	id := c.Param("id")

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var blog models.Blog
	blogCollection := database.GetCollection("blogs")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = blogCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&blog)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Blog post not found"})
		return
	}

	response := BlogResponse{
		ID:          blog.ID.Hex(),
		Title:       blog.Title,
		Description: blog.Description,
		UserID:      blog.UserID,
	}

	c.JSON(http.StatusOK, response)
}
