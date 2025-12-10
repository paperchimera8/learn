package cache

import (
	"context"
	"encoding/json"
	"taskmanager/models"
	"time"

	"github.com/redis/go-redis/v9"
)

type TaskService struct {
	taskRepo TaskRepository
	Redis    *redis.Client
}

var ctx = context.Background()

type TaskRepository interface {
	Create(task *models.Task) error
	FindByID(id uint, userID uint) (*models.Task, error)
	FindAllByUserID(userID uint) ([]models.Task, error)
	Update(id uint, userID uint, updates *models.Task) error
	Delete(id uint, userID uint) error
	FindPendingTasks() ([]models.Task, error)
}

func (s *TaskService) GetNewTasks() ([]models.Task, error) {
	cacheKey := "tasks: new"
	cached, err := s.Redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var tasks []models.Task
		json.Unmarshal([]byte(cached), &tasks)
		return tasks, nil
	}
	tasks, err := s.taskRepo.FindPendingTasks()
	if err != nil {
		return nil, err
	}
	data, _ := json.Marshal(tasks)
	s.Redis.Set(ctx, cacheKey, data, 30*time.Second)
	return tasks, nil
}
