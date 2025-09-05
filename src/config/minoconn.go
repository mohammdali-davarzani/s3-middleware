package config

import (
	"fmt"

	"github.com/minio/madmin-go"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func ConnectMinio(minioHost, minioPort, minioAccessKey, minioSecretKey string) (*minio.Client, error) {
	endpoint := fmt.Sprintf("%s:%s", minioHost, minioPort)
	useSSL := false

	return minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(minioAccessKey, minioSecretKey, ""),
		Secure: useSSL,
	})
}

func ConnectMinioAdmin(minioHost, minioPort, minioAccessKey, minioSecretKey string) (*madmin.AdminClient, error) {
	endpoint := fmt.Sprintf("%s:%s", minioHost, minioPort)
	useSSL := false

	return madmin.New(endpoint, minioAccessKey, minioSecretKey, useSSL)
}
