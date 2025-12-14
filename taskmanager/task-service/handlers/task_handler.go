package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"task-service/models"
)

type TaskHandler struct {
	taskService TaskService
}

type TaskService interface {
	CreateTask(task *models.Task) error
	GetTask(id uint, userID uint) (*models.Task, error)
	GetAllTasksByUser(userID uint) ([]models.Task, error)
	UpdateTask(id uint, userID uint, updates *models.Task) error
	DeleteTask(id uint, userID uint) error
	GetPendingTasks() ([]models.Task, error)
}

func NewTaskHandler(ts TaskService) *TaskHandler {
	return &TaskHandler{taskService: ts}
}

func (h *TaskHandler) HandleTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	userID := r.Context().Value("user_id").(uint)

	switch r.Method {
	case http.MethodGet:
		h.handleGet(w, r, userID)
	case http.MethodPost:
		h.handlePost(w, r, userID)
	case http.MethodPut:
		h.handlePut(w, r, userID)
	case http.MethodDelete:
		h.handleDelete(w, r, userID)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *TaskHandler) handleGet(w http.ResponseWriter, r *http.Request, userID uint) {
	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	if idStr == "" {
		tasks, err := h.taskService.GetAllTasksByUser(userID)
		if err != nil {
			http.Error(w, "Error fetching tasks", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(tasks)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	task, err := h.taskService.GetTask(uint(id), userID)
	if h.handleError(w, err) {
		return
	}
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) handlePost(w http.ResponseWriter, r *http.Request, userID uint) {
	var task models.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	task.UserID = userID
	err = h.taskService.CreateTask(&task)
	if err != nil {
		http.Error(w, "Error creating task", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) handlePut(w http.ResponseWriter, r *http.Request, userID uint) {
	id, err := h.getID(r)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var updates models.Task
	if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.taskService.UpdateTask(id, userID, &updates); h.handleError(w, err) {
		return
	}
	json.NewEncoder(w).Encode(updates)
}

func (h *TaskHandler) handleDelete(w http.ResponseWriter, r *http.Request, userID uint) {
	id, err := h.getID(r)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	if err := h.taskService.DeleteTask(id, userID); h.handleError(w, err) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) getID(r *http.Request) (uint, error) {
	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	return uint(id), err
}

func (h *TaskHandler) handleError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if err == sql.ErrNoRows {
		http.Error(w, "Task not found", http.StatusNotFound)
	} else {
		http.Error(w, "Error processing request", http.StatusInternalServerError)
	}
	return true
}
