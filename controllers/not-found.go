package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func EndpointNotFound(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{"message": "endpoint not found"})
}

func MethodNotAllowed(c *gin.Context) {
	c.JSON(http.StatusMethodNotAllowed, gin.H{"message": "method not allowed"})
}
