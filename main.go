package main

import (
	controller "CNADAssignment2_T03_Team3/client" // Import controller package for handling HTTP requests
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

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

	// Set the timezone to Singapore (SGT)
	location, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		log.Fatal("Error loading Singapore timezone:", err)
	}

	// Set the global time zone for all time operations
	time.Local = location

	// Get current time in Singapore timezone
	now := time.Now().In(location)
	fmt.Println("Current time in Singapore:", now.Format("2006-01-02 15:04:05"))

	// Keep the main program running
	select {}
}

// setupMainGatewayHandlers initializes the main gateway endpoints
func setupMainGatewayHandlers(db *sql.DB) http.Handler {
	// User Service
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		controller.IndexHandler(w, r)
	})
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		controller.LoginHandler(w, r, db)
	})
	mux.HandleFunc("/registerSuccess", func(w http.ResponseWriter, r *http.Request) {
		controller.RegisterSuccessHandler(w, r)
	})
	mux.HandleFunc("/forgotPasswordSuccess", func(w http.ResponseWriter, r *http.Request) {
		controller.ForgotPasswordSuccessHandler(w, r)
	})
	mux.HandleFunc("/resetPasswordSuccess", func(w http.ResponseWriter, r *http.Request) {
		controller.ResetPasswordSuccessHandler(w, r)
	})
	mux.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		controller.HomeHandler(w, r)
	})
	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		controller.RegisterHandler(w, r, db)
	})
	mux.HandleFunc("/verify", func(w http.ResponseWriter, r *http.Request) {
		controller.VerifyHandler(w, r, db)
	})

	mux.HandleFunc("/forgotPassword", func(w http.ResponseWriter, r *http.Request) {
		controller.ForgotPasswordHandler(w, r, db)
	})
	mux.HandleFunc("/resetPassword", func(w http.ResponseWriter, r *http.Request) {
		controller.ResetPasswordHandler(w, r, db)
	})

	mux.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {
		controller.ProfileHandler(w, r, db)
	})
	mux.HandleFunc("/profileUpdateSuccessHandler", func(w http.ResponseWriter, r *http.Request) {
		controller.ProfileUpdateSuccessHandler(w, r)
	})

	mux.HandleFunc("/logout", func(w http.ResponseWriter, r *http.Request) {
		controller.LogoutHandler(w, r)
	})

	// Assessment Service
	mux.HandleFunc("/assessment", func(w http.ResponseWriter, r *http.Request) {
		controller.AssessmentHandler(w, r, db)
	})
	mux.HandleFunc("/assessmentresult", func(w http.ResponseWriter, r *http.Request) {
		controller.AssessmentResultHandler(w, r, db)
	})
	mux.HandleFunc("/assessmenthistory", func(w http.ResponseWriter, r *http.Request) {
		controller.AssessmentResultsHistoryHandler(w, r, db)
	})

	// Appointment Service
	mux.HandleFunc("/view_appointments", func(w http.ResponseWriter, r *http.Request) {
		controller.ViewAppointments(w, r, db)
	})
	mux.HandleFunc("/avail_timeslots", func(w http.ResponseWriter, r *http.Request) {
		controller.AvailableTimeslots(w, r, db)
	})
	mux.HandleFunc("/confirm-appointment", func(w http.ResponseWriter, r *http.Request) {
		controller.ConfirmAppointment(w, r, db)
	})
	mux.HandleFunc("/delete-appointment", func(w http.ResponseWriter, r *http.Request) {
		controller.DeleteAppointment(w, r, db)
	})
	mux.HandleFunc("/update-appointment", func(w http.ResponseWriter, r *http.Request) {
		controller.UpdateAppointment(w, r, db)
	})

	// Clinic Service
	mux.HandleFunc("/clinics", func(w http.ResponseWriter, r *http.Request) {
		controller.GetClinicsHandler(w, r, db)
	})
	mux.HandleFunc("/clinic", func(w http.ResponseWriter, r *http.Request) {
		controller.GetClinicByIDHandler(w, r, db)
	})
	mux.HandleFunc("/getClinicByTimeslot", func(w http.ResponseWriter, r *http.Request) {
		controller.GetClinicByTimeslotHandler(w, r, db)
	})
	mux.HandleFunc("/getNearestClinics", func(w http.ResponseWriter, r *http.Request) {
		controller.GetNearestClinicsHandler(w, r, db)
	})

	return mux
}
