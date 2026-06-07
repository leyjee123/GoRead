package main

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID     int
	Title  string
	Author string
	Read   bool
}

var nextID = 1
var books = []Book{}

func getBooks(c *gin.Context) {
	c.JSON(http.StatusOK, books)
}

func createBook(c *gin.Context) {
	var payload struct {
		Title  string `json:"title"`
		Author string `json:"author"`
	}

	//error validations start
	if err := c.BindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var title = strings.TrimSpace(payload.Title)
	var author = strings.TrimSpace(payload.Author)

	if title == "" || author == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title and author are required"})
		return
	}
	if utf8.RuneCountInString(title) > 200 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title too long."})
		return
	}
	if utf8.RuneCountInString(author) > 200 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "author name too long."})
		return
	}
	//error validations end

	book := Book{
		ID:     nextID,
		Title:  payload.Title,
		Author: payload.Author,
		Read:   false,
	}
	nextID++
	books = append(books, book)

	c.JSON(http.StatusCreated, book)
}

func getBookByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	for _, book := range books {
		if book.ID == id {
			c.JSON(http.StatusOK, book)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
}

func toggleRead(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	for i := range books {
		if books[i].ID == id {
			books[i].Read = !books[i].Read
			c.JSON(http.StatusOK, books[i])
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
}

func deleteBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	for i := range books {
		if books[i].ID == id {
			books = append(books[:i], books[i+1:]...)
			c.Status(http.StatusNoContent)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
}

func main() {
	r := gin.Default() //initiate default gin router
	r.GET("/books", getBooks)
	r.POST("/books", createBook)
	r.GET("/books/:id", getBookByID)
	r.PATCH("/books/:id", toggleRead)
	r.DELETE("/books/:id", deleteBook)

	r.Run(":8080")

}
