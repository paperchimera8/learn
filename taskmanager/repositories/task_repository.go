package repositories

import (
	"database/sql"
	"taskmanager/models"
)

type TaskRepository interface {
	Create(task *models.Task) error
	FindByID(id uint, userID uint) (*models.Task, error)
	FindAllByUserID(userID uint) ([]models.Task, error)
	Update(id uint, userID uint, updates *models.Task) error
	Delete(id uint, userID uint) error
	FindPendingTasks() ([]models.Task, error)
}

type taskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(task *models.Task) error {
	query := `INSERT INTO tasks (title, description, status, user_id) VALUES ($1, $2, $3, $4) RETURNING id`
	return r.db.QueryRow(query, task.Title, task.Description, task.Status, task.UserID).Scan(&task.ID)
}

func (r *taskRepository) FindByID(id uint, userID uint) (*models.Task, error) {
	task := &models.Task{}
	query := `SELECT id, title, description, status, user_id FROM tasks WHERE id = $1 AND user_id = $2`
	err := r.db.QueryRow(query, id, userID).Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.UserID)
	if err != nil {
		return nil, err
	}
	return task, nil
}

func (r *taskRepository) FindAllByUserID(userID uint) ([]models.Task, error) {
	query := `SELECT id, title, description, status, user_id FROM tasks WHERE user_id = $1`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.UserID); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

func (r *taskRepository) Update(id uint, userID uint, updates *models.Task) error {
	query := `UPDATE tasks SET title = $1, description = $2, status = $3 WHERE id = $4 AND user_id = $5`
	result, err := r.db.Exec(query, updates.Title, updates.Description, updates.Status, id, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *taskRepository) Delete(id uint, userID uint) error {
	query := `DELETE FROM tasks WHERE id = $1 AND user_id = $2`
	result, err := r.db.Exec(query, id, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (r *taskRepository) FindPendingTasks() ([]models.Task, error) {
	query := `SELECT id, title, description, status, user_id FROM tasks WHERE status = $1`
	rows, err := r.db.Query(query, "pending")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.UserID); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}
