package main

import (
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stamatogabriel/api-go-gin/controllers"
	"github.com/stretchr/testify/assert"
)

func RoutesTestSetup() *gin.Engine {
	r := gin.Default()

	return r
}

func TestHealthCheck(t *testing.T) {
	r := RoutesTestSetup()

	r.GET("/ping", controllers.HealthCheck)

	req, _ := http.NewRequest("GET", "/ping", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	assert.Equal(t, http.StatusOK, resp.Code)

	mockResponse := `{"message":"pong"}`

	assert.Equal(t, mockResponse, resp.Body.String())
	responseBody, _ := ioutil.ReadAll(resp.Body)
	assert.Equal(t, mockResponse, string(responseBody))
}
