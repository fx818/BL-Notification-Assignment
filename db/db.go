package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("❌ Error loading .env file")
	}

	host := os.Getenv("PGHOST")
	user := os.Getenv("PGUSER")
	password := os.Getenv("PGPASSWORD")
	dbname := os.Getenv("PGDATABASE")
	sslmode := os.Getenv("PGSSLMODE")

	port := "5432"

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode,
	)

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("❌ DB open failed:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("❌ DB connection failed:", err)
	}

	log.Println("✅ Database connected successfully")

	// Auto-create tables
	createTables()
}

func createTables() {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100),
		email VARCHAR(100),
		age INT,
		location VARCHAR(100),
		distance DOUBLE PRECISION,
		category VARCHAR(50),
		retail BOOLEAN
	);
	`

	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal("❌ Failed to create users table:", err)
	}
	log.Println("✅ users table is ready")

	notificationQuery := `
	CREATE TABLE IF NOT EXISTS notifications (
		id SERIAL PRIMARY KEY,
		message TEXT,
		"to" VARCHAR(100),
		"from" VARCHAR(100),
		status VARCHAR(50),
		priority VARCHAR(50),
		sent_at TIMESTAMP
	);
	`
	_, er := DB.Exec(notificationQuery)

	if er != nil {
		log.Fatal("❌ Failed to create notifications table:", er)
	}

	buyleadQuery := `
	CREATE TABLE IF NOT EXISTS buyleads (
		id SERIAL PRIMARY KEY,
		name VARCHAR(100),
		description TEXT,
		postedby VARCHAR(100),
		quantity INT,
		budget FLOAT,
		location VARCHAR(100),
		category VARCHAR(50),
		distance DOUBLE PRECISION,
		retail BOOLEAN
	);
	`
	_, errr := DB.Exec(buyleadQuery)
	if errr != nil {
		log.Fatal("❌ Failed to create buyleads table:", errr)
	}

	log.Println("✅ buyleads table is ready")
}
