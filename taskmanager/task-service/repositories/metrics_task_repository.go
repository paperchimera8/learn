package repositories

import (
	"time"

	"task-service/metrics"
	"task-service/models"
)

type TaskRepository interface {
	Create(task *models.Task) error
	FindByID(id uint, userID uint) (*models.Task, error)
	FindAllByUserID(userID uint) ([]models.Task, error)
	Update(id uint, userID uint, updates *models.Task) error
	Delete(id uint, userID uint) error
	FindPendingTasks() ([]models.Task, error)
}

// MetricsTaskRepository - обёртка над TaskRepository для сбора метрик через Prometheus
type MetricsTaskRepository struct {
	repo    TaskRepository
	storage *metrics.Storage
}

// NewMetricsTaskRepository создаёт обёртку с метриками
func NewMetricsTaskRepository(repo TaskRepository, storage *metrics.Storage) TaskRepository {
	return &MetricsTaskRepository{
		repo:    repo,
		storage: storage,
	}
}

// Create - просто прокси-вызов без метрик
func (m *MetricsTaskRepository) Create(task *models.Task) error {
	return m.repo.Create(task)
}

// FindByID - просто прокси-вызов без метрик
func (m *MetricsTaskRepository) FindByID(id uint, userID uint) (*models.Task, error) {
	return m.repo.FindByID(id, userID)
}

// FindAllByUserID - просто прокси-вызов без метрик
func (m *MetricsTaskRepository) FindAllByUserID(userID uint) ([]models.Task, error) {
	return m.repo.FindAllByUserID(userID)
}

// Update - просто прокси-вызов без метрик
func (m *MetricsTaskRepository) Update(id uint, userID uint, updates *models.Task) error {
	return m.repo.Update(id, userID, updates)
}

// Delete - просто прокси-вызов без метрик
func (m *MetricsTaskRepository) Delete(id uint, userID uint) error {
	return m.repo.Delete(id, userID)
}

// FindPendingTasks с подсчетом avg time обработки
func (m *MetricsTaskRepository) FindPendingTasks() ([]models.Task, error) {
	start := time.Now()
	result, err := m.repo.FindPendingTasks()
	duration := time.Since(start)

	// Записываем время обработки для расчета среднего
	if err == nil && len(result) > 0 {
		m.storage.RecordTaskProcessingTime(duration)
	}

	return result, err
}
