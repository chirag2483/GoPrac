package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gogo/models"
)

func GetBooks(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, models.Books)
}

func GetBookById(c *gin.Context) {
	id := c.Param("id")
	book, err := models.GetBookByID(id)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	c.IndentedJSON(http.StatusOK, book)
}

func CreateBook(c *gin.Context) {
	var newBook models.Book

	if err := c.BindJSON(&newBook); err != nil {
		return
	}

	models.Books = append(models.Books, newBook)
	c.IndentedJSON(http.StatusCreated, newBook)
}

func CheckoutBook(c *gin.Context) {
	id := c.Param("id")

	book, err := models.GetBookByID(id)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	if book.Quantity <= 0 {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": "book is not available"})
		return
	}

	book.Quantity -= 1
	c.IndentedJSON(http.StatusOK, book)
}

func ReturnBook(c *gin.Context) {
	id := c.Param("id")

	book, err := models.GetBookByID(id)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	book.Quantity += 1
	c.IndentedJSON(http.StatusOK, book)
}

func Health(c *gin.Context) {
	ref := "server is healthy and running "
	c.IndentedJSON(http.StatusOK, ref)
}
