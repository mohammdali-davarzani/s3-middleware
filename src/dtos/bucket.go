package dtos

type BucketType string

const (
	Public  BucketType = "public"
	Private BucketType = "private"
)

func (t BucketType) IsValid() bool {
	return t == Public || t == Private
}

type Bucket struct {
	Id          int64
	Fullname    string
	Name        string     `json:"name"`
	ServiceName string     `json:"service_name"`
	AppToken    string     `json:"token"`
	Type        BucketType `json:"type"`
	Quota       uint64     `json:"quota"`
}

type ObjectInfo struct {
	Key          string `json:"key"`
	Size         int64  `json:"size"`
	LastModified string `json:"last_modified"`
}
