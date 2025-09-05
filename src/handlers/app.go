package handlers

import (
	"minio-wrapper/src/config"
	"minio-wrapper/src/dtos"
	"minio-wrapper/src/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateApp(rdb *config.RedisClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		var app dtos.App

		err := c.ShouldBindJSON(&app)

		if err != nil {

			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

			return
		}

		code := http.StatusCreated

		response := services.CreateApp(&app, *rdb)

		if !response.Success {
			code = http.StatusBadRequest
		}

		c.JSON(code, response)
	}

}

func ListBuckets(rdb *config.RedisClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Query("token")

		code := http.StatusOK

		response := services.ListBuckets(*rdb, token)
		if !response.Success {
			code = http.StatusInternalServerError
		}

		c.JSON(code, response)

	}
}
