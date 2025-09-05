package handlers

import (
	"minio-wrapper/src/config"
	"minio-wrapper/src/dtos"
	"minio-wrapper/src/services"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/minio/madmin-go"
	"github.com/minio/minio-go/v7"
)

func CreateBucket(rdb *config.RedisClient, minioClient *minio.Client, minioAdminClient *madmin.AdminClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		var bucket dtos.Bucket

		err := c.ShouldBindJSON(&bucket)

		if err != nil {

			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

			return
		}

		code := http.StatusCreated

		response := services.CreateBucket(c, &bucket, *rdb, *minioClient, *minioAdminClient)

		if !response.Success {
			code = http.StatusBadRequest
		}

		c.JSON(code, response)
	}

}

func GetObjects(rdb *config.RedisClient, minioClient *minio.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		requestedToken := c.Query("token")
		requestBucket := c.Query("bucket")

		code := http.StatusOK

		appBucket, err := rdb.GetKey(requestBucket)
		if err != nil {
			code = http.StatusBadRequest
			c.JSON(code, dtos.Response{Success: false, Message: "Cannot find bucket!!"})
			return
		}

		if appBucket["app_token"] != requestedToken || appBucket["type"] == "private" {
			code = http.StatusForbidden
			c.JSON(code, dtos.Response{Success: false, Message: "Don't have access to bucket!!"})
			return
		}

		response := services.GetObjects(c, requestBucket, *rdb, *minioClient)

		if !response.Success {
			code = http.StatusInternalServerError
		}

		c.JSON(code, response)
	}

}
