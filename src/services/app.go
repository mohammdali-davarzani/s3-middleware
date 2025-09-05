package services

import (
	"fmt"
	"log"
	"minio-wrapper/src/config"
	"minio-wrapper/src/dtos"

	"github.com/google/uuid"
)

func CreateApp(app *dtos.App, rdb config.RedisClient) dtos.Response {

	uuidResult, err := uuid.NewRandom()

	if err != nil {
		log.Fatal(err)
	}

	appID, err := rdb.Client.Incr(rdb.Ctx, "app:id").Result()
	if err != nil {
		return dtos.Response{Success: false, Message: fmt.Sprintf("Failed to create app %s", err)}
	}

	app.Id = appID

	app.Token = uuidResult.String()

	appData := map[string]interface{}{
		"id":       appID,
		"name":     app.Name,
		"team":     app.Team,
		"max_size": app.MaxSize,
		"token":    app.Token,
	}

	operationResult := rdb.Setkey(app.Token, appData)

	if operationResult.Error != nil {
		return dtos.Response{Success: false, Message: operationResult.Error.Error()}
	}
	return dtos.Response{Success: true, Data: appData}
}

func ListBuckets(rdb config.RedisClient, token string) dtos.Response {
	buckets, err := rdb.Client.SMembers(rdb.Ctx, fmt.Sprintf("%s:buckets", token)).Result()
	if err != nil || len(buckets) == 0 {
		return dtos.Response{Success: false, Message: "Cannot find buckets!!"}
	}
	return dtos.Response{Success: true, Data: buckets}
}
