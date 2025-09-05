package services

import (
	"fmt"
	"log"
	"minio-wrapper/src/config"
	"minio-wrapper/src/dtos"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/minio/madmin-go"
	"github.com/minio/minio-go/v7"
)

func CreateBucket(c *gin.Context, bucket *dtos.Bucket, rdb config.RedisClient,
	minioClient minio.Client, minioAdminClient madmin.AdminClient) dtos.Response {

	getApp, err := rdb.GetKey(bucket.AppToken)

	if err != nil {
		return dtos.Response{Success: false, Message: fmt.Sprintf("%s", err)}
	}

	app := &dtos.App{
		Id:      parseInt(getApp["id"]),
		Name:    getApp["name"],
		Team:    getApp["team"],
		MaxSize: parseInt(getApp["max_size"]),
		Token:   getApp["token"],
	}

	bucketName := fmt.Sprintf("%s-%s-%s-%s-%s", bucket.Type, app.Team, app.Name, bucket.ServiceName, bucket.Name)

	err = minioClient.MakeBucket(c, bucketName, minio.MakeBucketOptions{Region: "us-east-1", ObjectLocking: true})

	if err != nil {

		return dtos.Response{Success: false, Message: err.Error()}
	}

	// Set bucket quota
	quotaSizeBytes := bucket.Quota * 1024 * 1024
	err = minioAdminClient.SetBucketQuota(c, bucketName, &madmin.BucketQuota{
		Quota: quotaSizeBytes,
		Type:  madmin.HardQuota, // Use HardQuota or FIFOQuota
	})

	if err != nil {
		log.Println("Failed to set bucket quota:", err)
	}

	bucketId, err := rdb.Client.Incr(rdb.Ctx, "bucket:id").Result()

	bucket.Id = bucketId

	if bucket.Type == dtos.Public {

		policy := `{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":"*"},"Action":"s3:GetObject","Resource":"arn:aws:s3:::` + bucketName + `/*"}]}`
		err = minioClient.SetBucketPolicy(c, bucketName, policy)
		if err != nil {
			return dtos.Response{Success: false, Message: err.Error()}
		}
	}

	bucketData := map[string]interface{}{
		"id":           bucketId,
		"full_name":    bucketName,
		"name":         bucket.Name,
		"service_name": bucket.ServiceName,
		"app_token":    bucket.AppToken,
		"type":         string(bucket.Type),
		"quota":        quotaSizeBytes,
	}

	operationResult := rdb.Setkey(bucketName, bucketData)
	if operationResult.Error != nil {
		return dtos.Response{Success: false, Message: operationResult.Error.Error()}
	}

	_, err = rdb.Client.SAdd(rdb.Ctx, fmt.Sprintf("%s:buckets", bucket.AppToken), bucketName).Result()
	if err != nil {
		return dtos.Response{Success: false, Message: err.Error()}
	}

	return dtos.Response{Success: true, Data: bucketData}
}

func GetObjects(c *gin.Context, bucketName string, rdb config.RedisClient, minioClient minio.Client) dtos.Response {

	objectCh := minioClient.ListObjects(c, bucketName, minio.ListObjectsOptions{
		Recursive: true,
	})

	var objects []dtos.ObjectInfo
	for obj := range objectCh {
		if obj.Err != nil {
			return dtos.Response{Success: false, Message: obj.Err.Error()}
		}
		objects = append(objects, dtos.ObjectInfo{
			Key:          obj.Key,
			Size:         obj.Size,
			LastModified: obj.LastModified.String(),
		})
	}
	return dtos.Response{Success: true, Data: objects}

}

func parseInt(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}
