package routes

import (
	"github.com/gin-gonic/gin"
	"gogo/controllers"
)

func SetupRoutes(router *gin.Engine) {
	router.GET("/api/health", controllers.Health)
	router.GET("/api/books", controllers.GetBooks)
	router.GET("/api/books/:id", controllers.GetBookById)
	router.POST("/api/books/:id", controllers.CheckoutBook)
	router.POST("/api/books/return/:id", controllers.ReturnBook)
	router.POST("/api/books", controllers.CreateBook)
}
