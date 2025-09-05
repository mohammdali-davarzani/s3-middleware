package services

import (
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"minio-wrapper/src/dtos"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
)

func UploadFile(c *gin.Context, requestedData *dtos.UploadFile,
	minioClient *minio.Client, BucketType, secretKey string) dtos.Response {

	file, err := requestedData.FileData.File.Open()
	if err != nil {
		return dtos.Response{Success: false, Message: err.Error()}
	}

	defer file.Close()

	fileExtension := strings.Split(requestedData.FileData.File.Filename, ".")

	fileUuid := fmt.Sprintf("%s.%s", uuid.New().String(), fileExtension[len(fileExtension)-1])
	objectName := fmt.Sprintf("%s/%s", requestedData.FileData.Path, fileUuid)
	objectRealName := c.GetHeader("Object-Real-Name")
	objectContentType := c.GetHeader("Object-Content-Type")
	objectMetaData := map[string]string{
		"Object-Real-Name": objectRealName,
	}
	if objectContentType == "" {
		objectContentType = "application/octet-stream"
	}

	_, err = minioClient.PutObject(c, requestedData.BucketData.BucketName, objectName, file, -1,
		minio.PutObjectOptions{
			ContentType:  objectContentType,
			UserMetadata: objectMetaData,
		})
	if err != nil {
		return dtos.Response{Success: false, Message: err.Error()}
	}

	if dtos.BucketType(BucketType) == dtos.Public {
		urlPath := fmt.Sprintf("%s/%s", requestedData.BucketData.BucketName, objectName)
		return dtos.Response{Success: true, Data: urlPath}
	}

	plaintext := fmt.Sprintf("%s@%s@%s", requestedData.BucketData.BucketName, requestedData.BucketData.AppToken, objectName)
	urlPath, err := Encrypt([]byte(secretKey), []byte(plaintext))
	if err != nil {
		return dtos.Response{Success: false, Message: err.Error()}
	}

	c.Header("File-Extension", fileExtension[len(fileExtension)-1])

	url := fmt.Sprintf("api/v1/file/%s", hex.EncodeToString(urlPath))
	return dtos.Response{Success: true, Data: url}

}

func DownloadFile(c *gin.Context, bucketName, file string, minioClient *minio.Client) dtos.Response {

	object, err := minioClient.GetObject(c, bucketName, file, minio.GetObjectOptions{})
	if err != nil {
		return dtos.Response{Success: false, Message: err.Error()}
	}
	defer func(object *minio.Object) {
		err := object.Close()
		if err != nil {
			log.Println("Failed to close object:", err)
		}
	}(object)

	stat, err := object.Stat()
	if err != nil {
		return dtos.Response{Success: false, Message: err.Error()}
	}

	c.Header("Content-Disposition", "attachment; filename="+file)
	c.Header("Content-Type", stat.ContentType)

	buffer := make([]byte, 32*1024)
	if _, err := io.CopyBuffer(c.Writer, object, buffer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "File streaming error"})
		return dtos.Response{Success: false, Message: "Streaming error"}
	}

	return dtos.Response{Success: true, Data: stat}

}

func DeleteFile(c *gin.Context, bucketName, file string, minioClient *minio.Client) dtos.Response {

	err := minioClient.RemoveObject(c, bucketName, file, minio.RemoveObjectOptions{})
	if err != nil {
		return dtos.Response{Success: false, Message: err.Error()}
	}
	return dtos.Response{Success: true, Data: "The object successfully deleted"}

}
