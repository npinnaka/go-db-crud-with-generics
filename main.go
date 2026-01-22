package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"

	"go-db-crud-with-generics/internal/db"
	"go-db-crud-with-generics/internal/handler"
	"go-db-crud-with-generics/internal/store"
	"net/http"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	up := flag.Bool("up", false, "Run up migrations")
	down := flag.Bool("down", false, "Run down migrations")
	flag.Parse()

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"
	}

	if *up || *down {
		m, err := migrate.New(
			"file://migrations",
			dbURL,
		)
		if err != nil {
			log.Fatal(err)
		}

		if *up {
			fmt.Println("Running up migrations...")
			if err := m.Up(); err != nil && err != migrate.ErrNoChange {
				log.Fatal(err)
			}
			fmt.Println("Up migrations completed.")
		} else if *down {
			fmt.Println("Running down migrations...")
			if err := m.Down(); err != nil && err != migrate.ErrNoChange {
				log.Fatal(err)
			}
			fmt.Println("Down migrations completed.")
			return
		}
	}

	conn, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer dbClose(conn)

	queries := db.New(conn)
	userStore := store.NewUserStore(queries)
	orderStore := store.NewOrderStore(queries)

	userHandler := handler.NewUserHandler(userStore)
	orderHandler := handler.NewOrderHandler(orderStore)

	http.HandleFunc("POST /users", userHandler.CreateUser)
	http.HandleFunc("GET /users", userHandler.GetUser) // use ?id=X
	http.HandleFunc("GET /users/all", userHandler.ListUsers)
	http.HandleFunc("PUT /users", userHandler.UpdateUser)
	http.HandleFunc("DELETE /users", userHandler.DeleteUser) // use ?id=X

	http.HandleFunc("POST /orders", orderHandler.CreateOrder)
	http.HandleFunc("GET /orders", orderHandler.GetOrder)       // use ?id=X
	http.HandleFunc("GET /orders/all", orderHandler.ListOrders) // use ?user_id=X for filtering
	http.HandleFunc("PUT /orders", orderHandler.UpdateOrder)
	http.HandleFunc("DELETE /orders", orderHandler.DeleteOrder) // use ?id=X

	port := os.Getenv("PORT")
	if port == "" {
		port = "8888"
	}

	fmt.Printf("Server starting on port %s...\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

func dbClose(conn *sql.DB) {
	func(conn *sql.DB) {
		err := conn.Close()
		if err != nil {

		}
	}(conn)
}
