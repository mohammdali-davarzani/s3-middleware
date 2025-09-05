package handlers

import (
	"encoding/hex"
	"minio-wrapper/src/config"
	"minio-wrapper/src/dtos"
	"minio-wrapper/src/services"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/minio/minio-go/v7"
)

func UploadFile(rdb *config.RedisClient, minioClient *minio.Client, secretKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var requestData dtos.UploadFile

		err := c.ShouldBind(&requestData)

		if err != nil {

			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

			return
		}

		code := http.StatusOK

		appBucket, err := rdb.GetKey(requestData.BucketData.BucketName)
		if err != nil {
			code = http.StatusBadRequest
			c.JSON(code, dtos.Response{Success: false, Message: "Cannot find bucket!!"})
			return
		}

		appMaxSize, err := rdb.Client.HGet(rdb.Ctx, appBucket["app_token"], "max_size").Result()
		if err != nil {
			code = http.StatusBadRequest
			c.JSON(code, dtos.Response{Success: false, Message: "Cannot find app!!"})
			return
		}

		if appBucket["app_token"] != requestData.BucketData.AppToken {
			code = http.StatusForbidden
			c.JSON(code, dtos.Response{Success: false, Message: "Don't have access to bucket!!"})
			return
		}

		fileSize := requestData.FileData.File.Size
		if fileSize > parseInt(appMaxSize) {
			code = http.StatusBadRequest
			c.JSON(code, dtos.Response{Success: false, Message: "File size is more than app files max size"})
			return
		}

		response := services.UploadFile(c, &requestData, minioClient, appBucket["type"], secretKey)

		if !response.Success {
			code = http.StatusBadRequest
		}

		c.JSON(code, response)

	}
}

func DownloadFile(rdb *config.RedisClient, minioClient *minio.Client, secretKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		data := c.Param("data")
		requestToken := c.Query("token")

		code := http.StatusOK

		ciphertext, err := hex.DecodeString(data)
		if err != nil {
			code = http.StatusForbidden
			c.JSON(code, dtos.Response{Success: false, Message: "Undefined path"})
			return
		}

		decrypted, _ := services.Decrypt([]byte(secretKey), []byte(ciphertext))
		decryptedData := strings.Split(string(decrypted), "@")
		bucketName := decryptedData[0]
		appToken := decryptedData[1]
		file := decryptedData[2]

		if requestToken != appToken {
			code = http.StatusForbidden
			c.JSON(code, dtos.Response{Success: false, Message: "Don't have access to bucket!!"})
			return
		}

		appBucket, err := rdb.GetKey(bucketName)
		if err != nil {
			code = http.StatusBadRequest
			c.JSON(code, dtos.Response{Success: false, Message: "Cannot find bucket!!"})
			return
		}

		if appBucket["app_token"] != appToken {
			code = http.StatusForbidden
			c.JSON(code, dtos.Response{Success: false, Message: "Don't have access to bucket!!"})
			return
		}

		if dtos.Public == dtos.BucketType(appBucket["type"]) {
			code = http.StatusBadRequest
			c.JSON(code, dtos.Response{Success: false, Message: "The requested bucket is public!!!"})
			return
		}

		response := services.DownloadFile(c, bucketName, file, minioClient)

		if !response.Success {
			code = http.StatusBadRequest
		}

		// c.JSON(code, response)

	}
}

func DeleteFile(rdb *config.RedisClient, minioClient *minio.Client, secretKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		data := c.Param("data")
		requestToken := c.Query("token")
		code := http.StatusOK

		ciphertext, err := hex.DecodeString(data)
		if err != nil {
			code = http.StatusForbidden
			c.JSON(code, dtos.Response{Success: false, Message: "Undefined path"})
			return
		}

		decrypted, _ := services.Decrypt([]byte(secretKey), []byte(ciphertext))
		decryptedData := strings.Split(string(decrypted), "@")
		bucketName := decryptedData[0]
		appToken := decryptedData[1]
		file := decryptedData[2]

		if requestToken != appToken {
			code = http.StatusForbidden
			c.JSON(code, dtos.Response{Success: false, Message: "Don't have access to bucket!!"})
			return
		}

		appBucket, err := rdb.GetKey(bucketName)
		if err != nil {
			code = http.StatusBadRequest
			c.JSON(code, dtos.Response{Success: false, Message: "Cannot find bucket!!"})
			return
		}

		if appBucket["app_token"] != appToken {
			code = http.StatusForbidden
			c.JSON(code, dtos.Response{Success: false, Message: "Don't have access to bucket!!"})
			return
		}

		if dtos.Public == dtos.BucketType(appBucket["type"]) {
			code = http.StatusBadRequest
			c.JSON(code, dtos.Response{Success: false, Message: "The requested bucket is public!!!"})
			return
		}

		response := services.DeleteFile(c, bucketName, file, minioClient)

		if !response.Success {
			code = http.StatusBadRequest
		}

		c.JSON(code, response)
	}
}

func parseInt(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}
