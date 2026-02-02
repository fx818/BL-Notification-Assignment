package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"api/db"
	"api/models"
)

// Helper function to create a notification
func CreateNotification(message, to, from, status, priority string) error {
	query := `
		INSERT INTO notifications 
		(message, "to", "from", status, priority, sent_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := db.DB.Exec(
		query,
		message,
		to,
		from,
		status,
		priority,
		time.Now(),
	)
	return err
}

// CREATE Notification
func CreateNotificationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var notification models.Notification
	if err := json.NewDecoder(r.Body).Decode(&notification); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	err := CreateNotification(
		notification.Message,
		notification.To,
		notification.From,
		notification.Status,
		notification.Priority,
	)
	if err != nil {
		http.Error(w, "Failed to insert data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notification)
}

// ...

func GetAllNotificationsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rows, err := db.DB.Query(`
		SELECT id, message, "to", "from", status, priority, sent_at
		FROM notifications
	`)
	if err != nil {
		http.Error(w, "Failed to fetch data", http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	var notifications []models.Notification
	for rows.Next() {
		var notification models.Notification
		if err := rows.Scan(
			&notification.ID,
			&notification.Message,
			&notification.To,
			&notification.From,
			&notification.Status,
			&notification.Priority,
			&notification.SentAt,
		); err != nil {
			http.Error(w, "Failed to scan data", http.StatusInternalServerError)
			return
		}
		notifications = append(notifications, notification)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notifications)
}
