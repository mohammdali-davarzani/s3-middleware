package dtos

import (
	"mime/multipart"
)

type UploadFile struct {
	BucketData struct {
		AppToken   string `form:"token" binding:"required"`
		BucketName string `form:"bucket_name" binding:"required"`
	}
	FileData struct {
		File *multipart.FileHeader `form:"file" binding:"required"`
		Path string                `form:"path" binding:"required"`
	}
}
