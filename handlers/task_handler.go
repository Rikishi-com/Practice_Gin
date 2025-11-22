package handlers

import (
	"Practice_Gin/db"
	"Practice_Gin/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func SignupHandler (c *gin.Context){
	type SignupRequest struct {
		Username string `json: "username"`
		Password string `json: "password"`
	}

	var req SignupRequest

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error" : "入力データが不正です"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password),10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error" : "サーバーエラー"})
		return
	}

	user := models.User {
		Username: req.Username,
		Password: string(hashedPassword),
	}

	result := db.DB.Create(&user)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error" : "登録に失敗しました（すでに登録されている可能性あり）"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "ユーザ登録完了",
		"username":user.Username,
	})

}

func GetTasksHandler(c *gin.Context) {
	tasks := db.GetAllTasks()

	c.JSON(http.StatusOK, tasks)
}

func CreateTaskHandler(c *gin.Context) {
	var req models.CreateTaskRequest

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "リクエストが不正です:" + err.Error()})
		return
	}

	newTask := db.AddTask(req.Title)

	c.JSON(http.StatusCreated, newTask)
}

func UpdateTaskHandler(c *gin.Context) {
	idStr := c.Param("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "IDは数字である必要があります"})
		return
	}
	task, found := db.UpdateTaskDone(id)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "タスクが見つかりません"})
		return
	}
	c.JSON(http.StatusOK,task)

}
