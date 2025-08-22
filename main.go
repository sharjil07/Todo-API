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

type TodoUpdate struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Completed   *bool   `json:"completed,omitempty"`
	DueDate     *string `json:"duedate,omitempty"`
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
func todoascompletedornot(c *gin.Context) {
	id, ok := c.GetQuery("id")

	if !ok {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Missing id query parameter"})
		return
	}
	todo, err := getlistbyid(id)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Todo not found "})
		return
	}
	todo.Completed = !todo.Completed
	c.IndentedJSON(http.StatusOK, todo)
}

func updateTodo(c *gin.Context) {
	id := c.Param("id")

	todo, err := getlistbyid(id)
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Todo not found"})
		return
	}

	var updates TodoUpdate
	if err := c.BindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if updates.Title != nil {
		todo.Title = *updates.Title
	}
	if updates.Description != nil {
		todo.Description = *updates.Description
	}
	if updates.Completed != nil {
		todo.Completed = *updates.Completed
	}
	if updates.DueDate != nil {
		todo.DueDate = *updates.DueDate
	}

	c.IndentedJSON(http.StatusOK, todo)
}

func deleteTodo(c *gin.Context) {
	id := c.Param("id")

	index := -1
	for i, t := range list {
		if t.ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Todo not found"})
		return
	}

	list = append(list[:index], list[index+1:]...)
	c.IndentedJSON(http.StatusOK, gin.H{"message": "Todo deleted successfully"})
}

func main() {
	router := gin.Default()
	router.GET("/todolist", getAlllist)
	router.GET("/todolist/:id", listbyid)
	router.POST("/todolist/add", createTodo)
	router.PATCH("/todolist/completed", todoascompletedornot)
	router.PATCH("/todolist/:id", updateTodo)
	router.DELETE("/todolist/:id", deleteTodo)

	router.Run("localhost:8000")
}
