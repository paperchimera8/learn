package searchtasks

import (
	"encoding/json"
	"net/http"
	"task-service/models"
	"task-service/pkg/db"
)

func Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		http.Error(w, "Query doesn't exist", http.StatusBadRequest)
		return
	}
	rows, err := db.DB.Query(`
        SELECT id, title, description 
        FROM tasks 
        WHERE tsv @@ plainto_tsquery('russian', $1)
        LIMIT 50`, query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	tasks := []models.Task{}
	for rows.Next() {
		var t models.Task
		err := rows.Scan(&t.ID, &t.Title, &t.Description)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		tasks = append(tasks, t)
	}
	json.NewEncoder(w).Encode(tasks)
}
