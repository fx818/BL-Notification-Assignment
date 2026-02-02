package handlers

import (
	"encoding/json"
	"net/http"

	"api/db"
	"api/models"
)

func CreateBuyLeadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var buylead models.BuyLead
	if err := json.NewDecoder(r.Body).Decode(&buylead); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	query := `
		INSERT INTO buyleads 
		(name, description, postedby, quantity, budget, location, category, distance, retail)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`
	err := db.DB.QueryRow(
		query,
		buylead.Name,
		buylead.Description,
		buylead.PostedBy,
		buylead.Quantity,
		buylead.Budget,
		buylead.Location,
		buylead.Category,
		buylead.Distance,
		buylead.Retail,
	).Scan(&buylead.ID)
	if err != nil {
		http.Error(w, "Failed to insert data", http.StatusInternalServerError)
		return
	}

	allUsers, err := getAllUsers()
	if err != nil {
		http.Error(w, "Failed to fetch users", http.StatusInternalServerError)
		return
	}

	for _, user := range allUsers {

		if user.Category != "Seller" {
			continue
		}
		// Check category match
		if user.Distance - buylead.Distance < 10 && user.Retail == buylead.Retail {
			// Create notification for matching user
			if notifErr := CreateNotification(
				"New buy lead in your category: "+buylead.Name,
				user.Email,
				buylead.PostedBy,
				"unread",
				"high",
			); notifErr != nil {
				http.Error(w, "Failed to create notification", http.StatusInternalServerError)
				return
			}
		}

		if user.Distance - buylead.Distance < 30 && user.Distance - buylead.Distance >10 && user.Retail == buylead.Retail {
			// Create notification for matching user
			if notifErr := CreateNotification(
				"New buy lead in your category: "+buylead.Name,
				user.Email,
				buylead.PostedBy,
				"unread",
				"low",
			); notifErr != nil {
				http.Error(w, "Failed to create notification", http.StatusInternalServerError)
				return
			}
		}

	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(buylead)
}

func GetAllBuyLeadsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	rows, err := db.DB.Query(`
		SELECT id, name, description, postedby, quantity, budget, location, category, distance, retail
		FROM buyleads
	`)
	if err != nil {
		http.Error(w, "Failed to retrieve data", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var buyleads []models.BuyLead
	for rows.Next() {
		var buylead models.BuyLead
		if err := rows.Scan(
			&buylead.ID,
			&buylead.Name,
			&buylead.Description,
			&buylead.PostedBy,
			&buylead.Quantity,
			&buylead.Budget,
			&buylead.Location,
			&buylead.Category,
			&buylead.Distance,
			&buylead.Retail,
		); err != nil {
			http.Error(w, "Failed to scan data", http.StatusInternalServerError)
			return
		}
		buyleads = append(buyleads, buylead)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(buyleads)
}
