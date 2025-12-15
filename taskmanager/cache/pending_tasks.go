package cache

import (
	"context"
	"encoding/json"
	"task-service/models"
	"time"

	"github.com/redis/go-redis/v9"
)

// TaskRepository - интерфейс для работы с задачами
type TaskRepository interface {
	Create(task *models.Task) error
	FindByID(id uint, userID uint) (*models.Task, error)
	FindAllByUserID(userID uint) ([]models.Task, error)
	Update(id uint, userID uint, updates *models.Task) error
	Delete(id uint, userID uint) error
	FindPendingTasks() ([]models.Task, error)
}

// CachedTaskRepository - обёртка над TaskRepository с Redis кешированием
type CachedTaskRepository struct {
	repo  TaskRepository // Оригинальный repository (Store)
	redis *redis.Client  // Redis клиент для кеша
	ctx   context.Context
}

// NewCachedTaskRepository создаёт обёртку с кешированием
func NewCachedTaskRepository(repo TaskRepository, redisClient *redis.Client) TaskRepository {
	return &CachedTaskRepository{
		repo:  repo,
		redis: redisClient,
		ctx:   context.Background(),
	}
}

// Create - прокидываем без кеша
func (c *CachedTaskRepository) Create(task *models.Task) error {
	return c.repo.Create(task)
}

// FindByID - прокидываем без кеша
func (c *CachedTaskRepository) FindByID(id uint, userID uint) (*models.Task, error) {
	return c.repo.FindByID(id, userID)
}

// FindAllByUserID - прокидываем без кеша
func (c *CachedTaskRepository) FindAllByUserID(userID uint) ([]models.Task, error) {
	return c.repo.FindAllByUserID(userID)
}

// Update - прокидываем без кеша
func (c *CachedTaskRepository) Update(id uint, userID uint, updates *models.Task) error {
	return c.repo.Update(id, userID, updates)
}

// Delete - прокидываем без кеша
func (c *CachedTaskRepository) Delete(id uint, userID uint) error {
	return c.repo.Delete(id, userID)
}

// FindPendingTasks получает pending задачи с кешированием
func (c *CachedTaskRepository) FindPendingTasks() ([]models.Task, error) {
	cacheKey := "tasks:pending"

	// Пробуем получить из кеша
	cached, err := c.redis.Get(c.ctx, cacheKey).Result()
	if err == nil {
		var tasks []models.Task
		if err := json.Unmarshal([]byte(cached), &tasks); err == nil {
			return tasks, nil
		}
	}

	// Если в кеше нет - идём в оригинальный Store (БД)
	tasks, err := c.repo.FindPendingTasks()
	if err != nil {
		return nil, err
	}

	// Сохраняем в кеш на 30 секунд
	data, _ := json.Marshal(tasks)
	c.redis.Set(c.ctx, cacheKey, data, 30*time.Second)

	return tasks, nil
}
