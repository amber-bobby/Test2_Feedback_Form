package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/amber-bobby/Test2_Feedback_Form/internal/data"
)

type Handler struct {
	DB *sql.DB
}

func enableCORS(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Handle preflight request
	if r.Method == http.MethodOptions {
		return true
	}
	return false
}

// --- CRUD OPERATIONS ---

func (h *Handler) CreateFeedback(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var fb data.Feedback
	if err := readJSON(w, r, &fb); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	query := `INSERT INTO feedback (name, email, subject, message)
	          VALUES ($1, $2, $3, $4) RETURNING id`

	err := h.DB.QueryRow(query, fb.Name, fb.Email, fb.Subject, fb.Message).Scan(&fb.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, fb)
}

func (h *Handler) GetAllFeedback(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rows, err := h.DB.Query("SELECT id, name, email, subject, message FROM feedback")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var feedbacks []data.Feedback
	for rows.Next() {
		var fb data.Feedback
		if err := rows.Scan(&fb.ID, &fb.Name, &fb.Email, &fb.Subject, &fb.Message); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		feedbacks = append(feedbacks, fb)
	}

	writeJSON(w, http.StatusOK, feedbacks)
}

func (h *Handler) UpdateFeedback(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}

	var fb data.Feedback
	if err := readJSON(w, r, &fb); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	query := `UPDATE feedback SET name=$1, email=$2, subject=$3, message=$4 WHERE id=$5`
	_, err := h.DB.Exec(query, fb.Name, fb.Email, fb.Subject, fb.Message, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *Handler) DeleteFeedback(w http.ResponseWriter, r *http.Request) {
	if enableCORS(w, r) {
		return
	}

	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}

	_, err := h.DB.Exec("DELETE FROM feedback WHERE id=$1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// --- SPECIFIC FIELD GETTERS ---

func (h *Handler) GetNames(w http.ResponseWriter, r *http.Request) {
	h.fetchColumn(w, "name")
}

func (h *Handler) GetEmails(w http.ResponseWriter, r *http.Request) {
	h.fetchColumn(w, "email")
}

func (h *Handler) GetSubjects(w http.ResponseWriter, r *http.Request) {
	h.fetchColumn(w, "subject")
}

func (h *Handler) GetMessages(w http.ResponseWriter, r *http.Request) {
	h.fetchColumn(w, "message")
}

// fetchColumn is an internal helper to dry up the specific getters
func (h *Handler) fetchColumn(w http.ResponseWriter, columnName string) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	query := "SELECT " + columnName + " FROM feedback"
	rows, err := h.DB.Query(query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var results []string
	for rows.Next() {
		var val string
		if err := rows.Scan(&val); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		results = append(results, val)
	}
	writeJSON(w, http.StatusOK, results)
}

// --- HELPERS ---

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func readJSON(w http.ResponseWriter, r *http.Request, data interface{}) error {
	return json.NewDecoder(r.Body).Decode(data)
}
