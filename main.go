package main

import (
	"log"
	"minio-wrapper/src/routes"
	"os"

	// "github.com/joho/godotenv"

	ginprometheus "github.com/zsais/go-gin-prometheus"

	"minio-wrapper/src/config"
	_ "net/http/pprof"

	"github.com/mvrilo/go-redoc"
)

func main() {

	redisHost := os.Getenv("REDIS_HOST")
	redisPort := os.Getenv("REDIS_PORT")
	minioHost := os.Getenv("MINIO_HOST")
	minioPort := os.Getenv("MINIO_PORT")
	minioAccessKeyID := os.Getenv("MINIO_ACCESSKEY")
	minioSecretAccessKey := os.Getenv("MINIO_SECRETKEY")
	// The Environments needed to use vault
	// vaultUser := os.Getenv("VAULT_USERNAME")
	// vaultPassword := os.Getenv("VAULT_PASSWORD")
	// vaultHost := os.Getenv("VAULT_HOST")
	// vaultPort := os.Getenv("VAULT_PORT")
	// secretPath := os.Getenv("VAULT_SECRET_PATH")
	// mountPath := os.Getenv("VAULT_MOUNT_PATH")

	rdb := config.NewRedisClient(redisHost, redisPort)

	minioClient, err := config.ConnectMinio(minioHost, minioPort, minioAccessKeyID, minioSecretAccessKey)
	if err != nil {
		log.Fatalln(err)
	}

	minioAdminClient, err := config.ConnectMinioAdmin(minioHost, minioPort, minioAccessKeyID, minioSecretAccessKey)
	if err != nil {
		log.Fatalln(err)
	}

	prom := ginprometheus.NewPrometheus("gin")

	doc := redoc.Redoc{
		Title:       "S3-Middleware",
		Description: "S3-Middleware Documentation For Developers",
		SpecFile:    "docs/openapi.yaml", // "./openapi.yaml"
		SpecPath:    "docs/openapi.yaml", // "/openapi.yaml"
		DocsPath:    "/docs",
	}

	// Also can use this codes to read secretKey from vault
	// vaultClient, err := config.ConnectVault(vaultHost, vaultPort, vaultUser, vaultPassword)
	// if err != nil {
	// 	log.Println(err)
	// }
	// ctx := context.Background()
	// key, err := vaultClient.Secrets.KvV2Read(ctx, secretPath, vault.WithMountPath(mountPath))
	// if err != nil {
	// 	log.Fatalln(err)
	// }
	// secretKey := key.Data.Data["secretKey"].(string)

	secretKey := "asfjioeqwnrwofaa"

	route := routes.Routes(minioClient, prom, doc, secretKey, minioAdminClient, rdb)
	route.Run(":8081")
}
