package db

import (
	"Practice_Gin/models"
)

var Tasks []models.Task

var nextTaskID int = 1

func GetAllTasks() []models.Task { // ここ質問
	return Tasks
}

func AddTask(title string) models.Task {
	newTask := models.Task{
		ID:    nextTaskID,
		Title: title,
		Done:  false,
	}

	Tasks = append(Tasks, newTask)

	nextTaskID++

	return newTask
}

func UpdateTaskDone(id int) (models.Task, bool) {
	for i, t := range Tasks {
		if t.ID == id {
			Tasks[i].Done = true
			return Tasks[i], true
		}
	}
	return models.Task{}, false
}
