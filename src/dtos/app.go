package dtos

type App struct {
	Id      int64
	Name    string `json:"name"`
	Team    string `json:"team"`
	MaxSize int64  `json:"max_size"`
	Token   string `json:"token"`
}
