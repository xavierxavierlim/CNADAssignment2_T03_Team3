package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
)

// store cookie
var store = sessions.NewCookieStore([]byte("your-secret-key"))

var userdb *sql.DB
var vehicledb *sql.DB
var reservationdb *sql.DB
var billingdb *sql.DB
var promotiondb *sql.DB

// AssessmentDB
var assessmentdb *sql.DB

// Initialize separate connections for each service
func init() {
	var err error

	// User Service DB
	dsnUser := "root:password123@tcp(127.0.0.1:3306)/UserServiceDB"
	userdb, err = sql.Open("mysql", dsnUser)
	if err != nil {
		log.Fatalf("Error connecting to the User Service database: %v", err)
	}
	if err := userdb.Ping(); err != nil {
		log.Fatalf("Error verifying User Service database: %v", err)
	}
	fmt.Println("User Service database connected successfully!")
}

// Start each service on a separate port
func main() {
	go startUserService()

	select {} // Block main thread indefinitely
}

// User Service
func startUserService() {
	r := mux.NewRouter()
	r.HandleFunc("/index", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})
	r.HandleFunc("/register", registerHandler)
	r.HandleFunc("/login", loginHandler)
	r.HandleFunc("/logout", logoutHandler)
	r.HandleFunc("/home", homeHandler)
	r.HandleFunc("/profile", profileHandler)
	r.HandleFunc("/verify", verifyHandler) // Email verification
	r.HandleFunc("/resend-verification", resendVerificationHandler)
	r.HandleFunc("/forgotPassword", forgotPasswordHandler) //forgot password page
	r.HandleFunc("/resetPassword", resetPasswordHandler)   // reset password page

	// Assessment Service
	r.HandleFunc("/assessment", assessmentHandler)
	// Assessment Result Service
	r.HandleFunc("/assessmentresult", assessmentResultHandler)
	// Assessment History
	r.HandleFunc("/assessmenthistory", assessmentHistoryHandler)

	fmt.Println("User Service running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handlers.CORS(
		handlers.AllowedOrigins([]string{
			"http://localhost:8081", // Vehicle Service
			"http://localhost:8080", // User Service
			"http://localhost:8082", // Reservation Service
			"http://localhost:8083", // Billing Service
			"http://localhost:8084", // Promotion Service
		}), // Frontend origin
		handlers.AllowedMethods([]string{"POST", "GET", "PUT", "DELETE"}),  // Allowed methods
		handlers.AllowedHeaders([]string{"Content-Type", "Authorization"}), // Allowed headers
	)(r)))
}
