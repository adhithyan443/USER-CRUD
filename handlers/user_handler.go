package handlers

import (
	"net/http"
	"strconv"
	"user-crud/database"
	"user-crud/models"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil { //automatically convert JSON request body into Go struct
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request Data",
			"details": err.Error(),
		})
		return
	}

	result := database.DB.Create(&user) // Save user to database using GORM

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create user",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{ //Return success response
		"message": "User created successfully",
		"user":    user,
	})
}

func (h *UserHandler) GetAllUsers(c *gin.Context) { //GET ALL USERS

	var users []models.User

	result := database.DB.Find(&users) //GORM: Fetch all users from database

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch users",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Users fetched Successfully",
		"users":   users,
		"count":   len(users),
	})
}

func (h *UserHandler) GetUserByID(c *gin.Context) { //GET USER BY ID
	idParam := c.Param("id")

	id, err := strconv.Atoi(idParam)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user ID",
		})
		return
	}
	var user models.User

	result := database.DB.First(&user, id) // GORM: Find user by ID

	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User fetched successfully",
		"user":    user,
	})
}

func (h *UserHandler) UpdatedUser(c *gin.Context) {
	idParam := c.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var user models.User

	result := database.DB.First(&user, id) // First check if user exists

	if result.Error != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": result.Error,
		})
		return
	}

	// Bind new data from request body (only fields sent will be updated)
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	//Save updateed User
	result = database.DB.Save(&user)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update user",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User updated successfully",
		"user":    user,
	})
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	result := database.DB.Delete(&models.User{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}

	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
		"id":      id,
	})

}
