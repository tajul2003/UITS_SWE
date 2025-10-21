package handlers

import (
	"context"
	"net/http"
	"time"
	"uits_swe/internal/database"
	"uits_swe/internal/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
)

func GetBlogs(c *gin.Context) {
	var blogs []models.Blog
	blogCollection := database.GetCollection("blogs")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := blogCollection.Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch blogs"})
		return
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &blogs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode blog data"})
		return
	}

	var blogResponses []BlogResponse
	for _, blog := range blogs {
		blogResponses = append(blogResponses, BlogResponse{
			ID:          blog.ID.Hex(),
			Title:       blog.Title,
			Description: blog.Description,
			UserID:      blog.UserID,
		})
	}

	if blogResponses == nil {
		blogResponses = make([]BlogResponse, 0)
	}

	c.JSON(http.StatusOK, blogResponses)
}
