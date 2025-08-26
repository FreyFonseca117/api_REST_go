package controllers

import (
	"api_rest_go/database"
	"api_rest_go/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GET /users
func GetUsers(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, first_name, last_name, age, email FROM users")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var u models.User
		rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Age, &u.Email)
		users = append(users, u)
	}
	c.JSON(http.StatusOK, users)
}

// GET /users/:id
func GetUser(c *gin.Context) {
	id := c.Param("id")
	var u models.User
	err := database.DB.QueryRow("SELECT id, first_name, last_name, age, email FROM users WHERE id=?", id).Scan(
		&u.ID, &u.FirstName, &u.LastName, &u.Age, &u.Email,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		return
	}
	c.JSON(http.StatusOK, u)
}

// POST /users
func CreateUser(c *gin.Context) {
	var newUser models.User
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := database.DB.Exec(
		"INSERT INTO users (id, first_name, last_name, age, email) VALUES (?, ?, ?, ?, ?)",
		newUser.ID, newUser.FirstName, newUser.LastName, newUser.Age, newUser.Email,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, newUser)
}

// PUT /users/:id
func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var updatedUser models.User
	if err := c.ShouldBindJSON(&updatedUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := database.DB.Exec(
		"UPDATE users SET first_name=?, last_name=?, age=?, email=? WHERE id=?",
		updatedUser.FirstName, updatedUser.LastName, updatedUser.Age, updatedUser.Email, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, updatedUser)
}

// DELETE /users/:id
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	_, err := database.DB.Exec("DELETE FROM users WHERE id=?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}
