package main

import (
	"log"
	"net/http"

	"api/db"
	"api/handlers"
)

func main() {
	db.Connect()

	http.HandleFunc("/api/users", handlers.GetAllUsersHandler)
	http.HandleFunc("/api/users/create", handlers.CreateUserHandler)
	http.HandleFunc("/api/notifications/create", handlers.CreateNotificationHandler)
	http.HandleFunc("/api/notifications", handlers.GetAllNotificationsHandler)
	http.HandleFunc("/api/buyleads/create", handlers.CreateBuyLeadHandler)
	http.HandleFunc("/api/buyleads", handlers.GetAllBuyLeadsHandler)
	log.Println("🚀 Server running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
