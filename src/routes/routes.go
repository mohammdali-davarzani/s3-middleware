package routes

import (
	"minio-wrapper/src/config"
	"minio-wrapper/src/handlers"

	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/minio/madmin-go"
	"github.com/minio/minio-go/v7"
	"github.com/mvrilo/go-redoc"
	ginredoc "github.com/mvrilo/go-redoc/gin"
	ginprometheus "github.com/zsais/go-gin-prometheus"
	"go.elastic.co/apm/module/apmgin/v2"
)

func Routes(minioClient *minio.Client,
	prom *ginprometheus.Prometheus, docs redoc.Redoc, secretKey string,
	minioAdminClient *madmin.AdminClient, rdb *config.RedisClient) *gin.Engine {

	route := gin.Default()

	pprof.Register(route)

	prom.Use(route)

	route.Use(apmgin.Middleware(route))

	route.Use(ginredoc.New(docs))

	apiV1 := route.Group("/api/v1")
	//apiV1.GET("/base-data", handlers.BaseData)

	app := apiV1.Group("/app")
	app.POST("/create", handlers.CreateApp(rdb))
	app.GET("/buckets", handlers.ListBuckets(rdb))

	bucket := apiV1.Group("/bucket")
	bucket.POST("/create", handlers.CreateBucket(rdb, minioClient, minioAdminClient))
	bucket.GET("/objects", handlers.GetObjects(rdb, minioClient))

	file := apiV1.Group("/file")
	file.POST("/upload", handlers.UploadFile(rdb, minioClient, secretKey))
	file.GET("/:data", handlers.DownloadFile(rdb, minioClient, secretKey))
	file.DELETE("/:data", handlers.DeleteFile(rdb, minioClient, secretKey))
	return route
}
