package routes

import (
	"blog-go-backend/controllers"
	"blog-go-backend/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine) {
	// public routes
	r.POST("/login", controllers.LoginUser)
	r.POST("/signup", controllers.SignupUser)
	r.POST("/logout", controllers.LogoutUser)
	r.POST("/token", middleware.CreateNewToken)

	// file routes
	r.POST("/file/upload", controllers.UploadImage)
	r.GET("/file/:filename", controllers.GetImage)

	// protected routes
	auth := r.Group("/", middleware.AuthenticateToken)
	{
		auth.POST("/create", controllers.CreatePost)
		auth.PUT("/update/:id", controllers.UpdatePost)
		auth.DELETE("/delete/:id", controllers.DeletePost)
		auth.GET("/post/:id", controllers.GetPost)
		auth.GET("/posts", controllers.GetAllPosts)
		auth.POST("/comment/new", controllers.NewComment)
		auth.GET("/comments/:id", controllers.GetComments)
		auth.DELETE("/comment/delete/:id", controllers.DeleteComment)
	}
}
