package store

import (
	"errors"
	"stability-test-task-api/models"
	"sync"
)

var (
	Tasks = []models.Task{
		{ID: 1, Title: "Learn Go", Done: false},
		{ID: 2, Title: "Build API", Done: false},
	}
	mutex  sync.RWMutex
	nextID = 3
)

func GetAllTasks() []models.Task {
	mutex.RLock()
	defer mutex.RUnlock()
	tasksCopy := make([]models.Task, len(Tasks))
	copy(tasksCopy, Tasks)
	return tasksCopy
}

func GetTaskByID(id int) (*models.Task, error) {
	mutex.RLock()
	defer mutex.RUnlock()
	for i := range Tasks {
		if Tasks[i].ID == id {
			taskCopy := Tasks[i]
			return &taskCopy, nil
		}
	}
	return nil, errors.New("task not found")
}

func AddTask(task *models.Task) {
	mutex.Lock()
	defer mutex.Unlock()
	task.ID = nextID
	nextID++
	Tasks = append(Tasks, *task)
}

func DeleteTask(id int) error {
	mutex.Lock()
	defer mutex.Unlock()
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return nil
		}
	}
	return errors.New("task not found")
}

func UpdateTask(id int, updatedTask *models.Task) error {
	mutex.Lock()
	defer mutex.Unlock()
	for i := range Tasks {
		if Tasks[i].ID == id {
			Tasks[i].Title = updatedTask.Title
			return nil
		}
	}
	return errors.New("task not found")
}

func MarkTaskAsDone(id int) error {
	mutex.Lock()
	defer mutex.Unlock()
	for i := range Tasks {
		if Tasks[i].ID == id {
			Tasks[i].Done = true
			return nil
		}
	}
	return errors.New("task not found")
}
