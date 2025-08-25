package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/stamatogabriel/api-go-gin/database"
	"github.com/stamatogabriel/api-go-gin/models"
)

func HandleGetName(c *gin.Context) {
	name := c.Params.ByName("name")

	c.JSON(http.StatusOK, gin.H{
		"message": "Hello," + name + "! How are you?",
	})
}

func CreateUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "could not read user info: " + err.Error(),
		})
		return
	}

	if err := models.ValidateUser(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid user info: " + err.Error(),
		})
		return
	}

	result := database.DB.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "could not save user: " + result.Error.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, &user)
}

func IndexUsers(c *gin.Context) {
	var users []models.User

	var searchEmail string
	var searchName string

	if name, ok := c.GetQuery("name"); ok {
		searchName = name
	}

	if email, ok := c.GetQuery("email"); ok {
		searchEmail = email
	}

	if err := database.DB.Where("name LIKE ? AND email LIKE ?", "%"+searchName+"%", "%"+searchEmail+"%").Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "could not list users: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, users)
}

func FindUserById(c *gin.Context) {
	id := c.Param("id")

	var user models.User
	if err := database.DB.First(&user, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "user not found: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

func EditUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := database.DB.First(&user, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "user not found: " + err.Error(),
		})
		return
	}

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "could not read user info: " + err.Error(),
		})
		return
	}

	if err := models.ValidateUser(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "invalid user info: " + err.Error(),
		})
		return
	}

	if err := database.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "could not update user: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := database.DB.First(&user, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "user not found: " + err.Error(),
		})
		return
	}

	if err := database.DB.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "could not delete user: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "user deleted successfully",
	})
}
