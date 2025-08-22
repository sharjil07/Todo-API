package main

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Todo struct {
	ID          string `json:"id,omitempty"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
	DueDate     string `json:"duedate"`
}

var list = []Todo{
	{ID: "1", Title: "Learn Golang", Description: "I have to learn Golang by Monday", Completed: true, DueDate: "Monday"},
	{ID: "2", Title: "Build Todo API", Description: "Practice building a REST API in Gin", Completed: false, DueDate: "Wednesday"},
	{ID: "3", Title: "Read Go Docs", Description: "Go through Go documentation for structs and slices", Completed: false, DueDate: "Friday"},
	{ID: "4", Title: "Practice DSA", Description: "Solve 2-3 Go problems on arrays and maps", Completed: false, DueDate: "Sunday"},
}

func getAlllist(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, list)
}
func listbyid(c *gin.Context) {
	id := c.Param("id")
	list, err := getlistbyid(id)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "not any list by this id"})
		return
	}
	c.IndentedJSON(http.StatusOK, list)
}
func getlistbyid(id string) (*Todo, error) {
	for i, l := range list {
		if l.ID == id {
			return &list[i], nil
		}
	}
	return nil, errors.New("List not found")
}
func createTodo(c *gin.Context) {
	var newList Todo
	if err := c.BindJSON(&newList); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	list = append(list, newList)
	c.IndentedJSON(http.StatusCreated, list)
}

func main() {
	router := gin.Default()
	router.GET("/todolist", getAlllist)
	router.GET("/todolist/:id", listbyid)
	router.POST("/todolist/add", createTodo)

	router.Run("localhost:8000")
}
