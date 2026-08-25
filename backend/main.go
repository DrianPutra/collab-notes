package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Gagal membaca file .env")
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	databaseURL := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost,
		dbPort,
		dbUser,
		dbPassword,
		dbName,
	)

	conn, err := pgx.Connect(
		context.Background(),
		databaseURL,
	)

	if err != nil {
		log.Fatal("Gagal terhubung ke database:", err)
	}

	defer conn.Close(context.Background())

	fmt.Println("Berhasil terhubung ke PostgreSQL!")

	http.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		rows, err := conn.Query(
			context.Background(),
			"SELECT id, username, email FROM users ORDER BY id",
		)

		if err != nil {
			http.Error(w, "Gagal mengambil users", http.StatusInternalServerError)
			return
		}

		defer rows.Close()

		users := []User{}

		for rows.Next() {
			var user User

			err := rows.Scan(
				&user.ID,
				&user.Username,
				&user.Email,
			)

			if err != nil {
				http.Error(w, "Gagal membaca user", http.StatusInternalServerError)
				return
			}

			users = append(users, user)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	})

	fmt.Println("Server berjalan di http://localhost:8080")

	err = http.ListenAndServe(":8080", nil)

	if err != nil {
		log.Fatal(err)
	}
}
