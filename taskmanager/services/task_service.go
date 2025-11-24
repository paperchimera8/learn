package services

import (
	"taskmanager/models"
	"taskmanager/repositories"
)

type TaskService interface {
	CreateTask(task *models.Task) error
	GetTask(id uint, userID uint) (*models.Task, error)
	GetAllTasksByUser(userID uint) ([]models.Task, error)
	UpdateTask(id uint, userID uint, updates *models.Task) error
	DeleteTask(id uint, userID uint) error
	GetPendingTasks() ([]models.Task, error)
}

type taskService struct {
	taskRepo repositories.TaskRepository
}

func NewTaskService(taskRepo repositories.TaskRepository) TaskService {
	return &taskService{taskRepo: taskRepo}
}

func (s *taskService) CreateTask(task *models.Task) error {
	return s.taskRepo.Create(task)
}

func (s *taskService) GetTask(id uint, userID uint) (*models.Task, error) {
	return s.taskRepo.FindByID(id, userID)
}

func (s *taskService) GetAllTasksByUser(userID uint) ([]models.Task, error) {
	return s.taskRepo.FindAllByUserID(userID)
}

func (s *taskService) UpdateTask(id uint, userID uint, updates *models.Task) error {
	return s.taskRepo.Update(id, userID, updates)
}

func (s *taskService) DeleteTask(id uint, userID uint) error {
	return s.taskRepo.Delete(id, userID)
}

func (s *taskService) GetPendingTasks() ([]models.Task, error) {
	return s.taskRepo.FindPendingTasks()
}
