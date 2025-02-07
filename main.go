package main

import (
	controller "CNADAssignment2_T03_Team3/client" // Import controller package for handling HTTP requests
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql" // MySQL driver for database interaction
	"github.com/gorilla/sessions"
	"github.com/joho/godotenv" // Package to load environment variables from a .env file
)

var store = sessions.NewCookieStore([]byte("your-secret-key"))

func main() {
	// Load environment variables from a .env file for configuration management
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env")
		return // Exit if .env file is not found or cannot be loaded
	}

	// Get database connection details from environment variables
	dbUser, dbPassword, dbHost, dbName := os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_HOST"), os.Getenv("DB_NAME")

	// Check if all necessary environment variables are set
	if dbUser == "" || dbPassword == "" || dbHost == "" || dbName == "" {
		log.Fatal("Database credentials not fully set in environment variables")
	}

	// Build DSN for database connection
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true", dbUser, dbPassword, dbHost, dbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Println("Database connection error:", err)
		log.Fatal("Failed to connect to the database")
	}
	defer db.Close() // Ensure the database connection is closed when the program exits

	// Define services and their ports
	services := []struct {
		name    string
		port    string
		handler http.Handler
	}{
		{"Main Gateway", ":8080", setupMainGatewayHandlers(db)},
	}

	// Start all services
	for _, service := range services {
		go func(serviceName, port string, handler http.Handler) {
			log.Printf("Starting %s on port %s...", serviceName, port)
			if err := http.ListenAndServe(port, handler); err != nil {
				log.Fatalf("%s failed: %v", serviceName, err)
			}
		}(service.name, service.port, service.handler)
	}

	// Keep the main program running
	select {}
}

// setupMainGatewayHandlers initializes the main gateway endpoints
func setupMainGatewayHandlers(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		controller.IndexHandler(w, r)
	})
	mux.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		controller.HomeHandler(w, r, store)
	})
	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		controller.RegisterHandler(w, r, db)
	})
	mux.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
		controller.VerifyHandler(w, r, db)
	})
	mux.HandleFunc("/resend-verification", func(w http.ResponseWriter, r *http.Request) {
		controller.ResendVerificationHandler(w, r, db)
	})
	mux.HandleFunc("/forgotPassword", func(w http.ResponseWriter, r *http.Request) {
		controller.ForgotPasswordHandler(w, r, db)
	})
	mux.HandleFunc("/resetPassword", func(w http.ResponseWriter, r *http.Request) {
		controller.ResetPasswordHandler(w, r, db)
	})
	//mux.HandleFunc("/details", func(w http.ResponseWriter, r *http.Request) {
	//	controller.DetailsHandler(w, r, db)
	//})
	mux.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {
		controller.ProfileHandler(w, r, db, store)
	})
	//mux.HandleFunc("/update", func(w http.ResponseWriter, r *http.Request) {
	//	controller.UpdateDetailsHandler(w, r, db)
	//})
	mux.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		controller.LogoutHandler(w, r, store)
	})
	mux.HandleFunc("/view_appointments", func(w http.ResponseWriter, r *http.Request) {
		controller.ViewAppointments(w, r, db)
	})
	mux.HandleFunc("/avail_timeslots", func(w http.ResponseWriter, r *http.Request) {
		controller.AvailableTimeslots(w, r, db)
	})
	mux.HandleFunc("/view_appointments", func(w http.ResponseWriter, r *http.Request) {
		controller.ViewAppointments(w, r, db)
	})
	mux.HandleFunc("/avail_timeslots", func(w http.ResponseWriter, r *http.Request) {
		controller.AvailableTimeslots(w, r, db)
	})
	mux.HandleFunc("/view_appointments", func(w http.ResponseWriter, r *http.Request) {
		controller.ViewAppointments(w, r, db)
	})
	mux.HandleFunc("/avail_timeslots", func(w http.ResponseWriter, r *http.Request) {
		controller.AvailableTimeslots(w, r, db)
	})
	mux.HandleFunc("/view_appointments", func(w http.ResponseWriter, r *http.Request) {
		controller.ViewAppointments(w, r, db)
	})
	mux.HandleFunc("/avail_timeslots", func(w http.ResponseWriter, r *http.Request) {
		controller.AvailableTimeslots(w, r, db)
	})
	mux.HandleFunc("/view_appointments", func(w http.ResponseWriter, r *http.Request) {
		controller.ViewAppointments(w, r, db)
	})
	mux.HandleFunc("/avail_timeslots", func(w http.ResponseWriter, r *http.Request) {
		controller.AvailableTimeslots(w, r, db)
	})
	return mux
}
