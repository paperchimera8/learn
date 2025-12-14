package services

import (
	"task-service/models"
)

type TaskService struct {
	taskRepo TaskRepository
}

type TaskRepository interface {
	Create(task *models.Task) error
	FindByID(id uint, userID uint) (*models.Task, error)
	FindAllByUserID(userID uint) ([]models.Task, error)
	Update(id uint, userID uint, updates *models.Task) error
	Delete(id uint, userID uint) error
	FindPendingTasks() ([]models.Task, error)
}

func NewTaskService(repo TaskRepository) *TaskService {
	service := TaskService{
		taskRepo: repo,
	}

	return &service
}

func (s *TaskService) CreateTask(task *models.Task) error {
	return s.taskRepo.Create(task)
}

func (s *TaskService) GetTask(id uint, userID uint) (*models.Task, error) {
	return s.taskRepo.FindByID(id, userID)
}

func (s *TaskService) GetAllTasksByUser(userID uint) ([]models.Task, error) {
	return s.taskRepo.FindAllByUserID(userID)
}

func (s *TaskService) UpdateTask(id uint, userID uint, updates *models.Task) error {
	return s.taskRepo.Update(id, userID, updates)
}

func (s *TaskService) DeleteTask(id uint, userID uint) error {
	return s.taskRepo.Delete(id, userID)
}

func (s *TaskService) GetPendingTasks() ([]models.Task, error) {
	return s.taskRepo.FindPendingTasks()
}
