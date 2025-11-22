package models

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type CreateTaskRequest struct {
	Title string `json:"title" binding:"required"`	//binding:requiredはtitleが必須というGinのパラメータ
}

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
