package router

import (
	"net/http"
	blogHandlers "uits_swe/internal/handlers/blogs"
	"uits_swe/internal/middlewares"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.Use(cors.Default())

	// --- Static Page Routes (Oporibortito) ---
	r.GET("/", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/products") })
	r.GET("/home", func(c *gin.Context) { c.File("../frontend/home.html") })
	r.GET("/about", func(c *gin.Context) { c.File("../frontend/about.html") })
	r.GET("/blog", func(c *gin.Context) { c.File("../frontend/blog.html") })

	// --- API Routes ---
	api := r.Group("/api")
	{

		blogRoutes := api.Group("/blog")
		{
			blogRoutes.GET("/", blogHandlers.GetBlogs)
			blogRoutes.GET("/:id", blogHandlers.GetBlogByID)

			securedBlogRoutes := blogRoutes.Group("/")
			securedBlogRoutes.Use(middlewares.AuthMiddleware())
			{
				securedBlogRoutes.POST("/", blogHandlers.CreateBlog)
				securedBlogRoutes.PUT("/:id", blogHandlers.UpdateBlog)
				securedBlogRoutes.DELETE("/:id", blogHandlers.DeleteBlog)
			}
		}
	}

	return r
}
