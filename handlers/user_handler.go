package handlers

import (
	"encoding/json"
	"net/http"

	"api/db"
	"api/models"
)

func getAllUsers() ([]models.UserData, error) {
	rows, err := db.DB.Query(`
		SELECT id, name, email, age, location, distance, category, retail
		FROM users
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []models.UserData
	for rows.Next() {
		var user models.UserData
		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Age,
			&user.Location,
			&user.Distance,
			&user.Category,
			&user.Retail,
		); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}


// CREATE USER
func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var user models.UserData
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	query := `
		INSERT INTO users 
		(name, email, age, location, distance, category, retail)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`

	err := db.DB.QueryRow(
		query,
		user.Name,
		user.Email,
		user.Age,
		user.Location,
		user.Distance,
		user.Category,
		user.Retail,
	).Scan(&user.ID)

	if err != nil {
		http.Error(w, "Failed to insert data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// GET ALL USERS
func GetAllUsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	users, err := getAllUsers()
	if err != nil {
		http.Error(w, "Failed to fetch data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
