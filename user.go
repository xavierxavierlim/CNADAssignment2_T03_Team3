package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"regexp"
	"strconv"
	"text/template"
	"time"
)

// Hash password
func hashPassword(password string) string {
	hash := sha256.New()
	hash.Write([]byte(password))
	return hex.EncodeToString(hash.Sum(nil))
}

// generate token
func generateVerificationToken() string {
	token := make([]byte, 32)
	_, err := rand.Read(token)
	if err != nil {
		log.Fatalf("Error generating token: %v", err)
	}
	return base64.URLEncoding.EncodeToString(token)
}

// Send the verification email
func sendVerificationEmail(email, token string) {
	log.Printf("Simulating email sending to %s with token: %s\n", email, token)
	// Generate the verification link
	link := fmt.Sprintf("http://localhost:8080/verify?token=%s", token)

	// Construct the message
	message := fmt.Sprintf("Subject: Email Verification\n\nClick on the following link to verify your email: %s", link)

	// Set up the email sender and SMTP server
	senderEmail := "frostreact@gmail.com" // sender email
	senderPassword := "opwaivxpbyzdzdgo"  //password retrieved from app password
	smtpServer := "smtp.gmail.com"
	smtpPort := "587" // Gmail's SMTP port

	// Authentication for the SMTP server
	auth := smtp.PlainAuth("", senderEmail, senderPassword, smtpServer)

	// Send the email
	err := smtp.SendMail(
		smtpServer+":"+smtpPort,
		auth,
		senderEmail,
		[]string{email}, // recipient email
		[]byte(message), // email content
	)

	if err != nil {
		log.Printf("Error sending email: %v\n", err)
	} else {
		log.Printf("Sent email to %s with verification link: %s\n", email, link)
	}
}

// Verify Handler
func verifyHandler(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	var userID int

	// Check if the token matches any user
	err := userdb.QueryRow("SELECT id FROM User WHERE verification_token = ?", token).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired token", http.StatusBadRequest)
		return
	}

	// Mark the user as verified
	_, err = userdb.Exec("UPDATE User SET is_verified = TRUE WHERE id = ?", userID)
	if err != nil {
		http.Error(w, "Error verifying user", http.StatusInternalServerError)
		return
	}
	// Render the verification success page
	tmpl, err := template.ParseFiles("verify.html")
	if err != nil {
		log.Printf("Template parsing error: %v\n", err)
		http.Error(w, "Internal server error.", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, struct {
		Message string
	}{Message: "Your email has been successfully verified! You can now log in."})
}

// validate email address when user registers
func isValidEmail(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}

// validate password when user registers
func isValidPassword(password string) bool {
	return len(password) >= 8 // Add more complexity checks if needed
}

// registerHandler handles both GET and POST requests for the registration form
func registerHandler(w http.ResponseWriter, r *http.Request) {
	// If the method is GET, serve the registration page with no error message
	if r.Method == http.MethodGet {
		// Parse the registration template
		tmpl, err := template.ParseFiles("register.html")
		if err != nil {
			// If there is an error in parsing, log the error and return an internal server error
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		// Serve the registration page with an empty error message
		tmpl.Execute(w, struct {
			ErrorMessage string
		}{ErrorMessage: ""})
		return
	}

	// If the method is POST, handle form submission
	if r.Method == http.MethodPost {
		// Parse the form values
		username := r.FormValue("username")
		email := r.FormValue("email")
		dob := r.FormValue("dob")
		contact := r.FormValue("contact")
		password := r.FormValue("password")
		log.Printf("Received registration data: username=%s, email=%s, dob=%s, contact=%s", username, email, dob, contact)

		// Check if username already exists
		var existingUsername string
		err := userdb.QueryRow("SELECT username FROM User WHERE username = ?", username).Scan(&existingUsername)
		if err != sql.ErrNoRows {
			renderError(w, "Username is already taken.")
			return
		}

		// Check if email already exists
		var existingEmail string
		err = userdb.QueryRow("SELECT email FROM User WHERE email = ?", email).Scan(&existingEmail)
		if err != sql.ErrNoRows {
			renderError(w, "Email is already in use.")
			return
		}

		// Validate email format
		if !isValidEmail(email) {
			renderError(w, "Invalid email format.")
			return
		}

		// Check if contact number already exists
		var existingContact string
		err = userdb.QueryRow("SELECT ContactNo FROM User WHERE ContactNo = ?", contact).Scan(&existingContact)
		if err != sql.ErrNoRows {
			renderError(w, "Contact number is already registered.")
			return
		}

		// Validate password length (must be at least 8 characters)
		if !isValidPassword(password) {
			renderError(w, "Password must be at least 8 characters long.")
			return
		}

		// Hash password
		passwordHash := hashPassword(password)

		// Generate verification token
		verificationToken := generateVerificationToken()

		// Insert into database
		_, err = userdb.Exec("INSERT INTO User (username, DateOfBirth, email, ContactNo, password_hash, verification_token) VALUES (?, ?, ?, ?, ?, ?)",
			username, dob, email, contact, passwordHash, verificationToken)
		if err != nil {
			http.Error(w, "Failed to register user. Please try again.", http.StatusInternalServerError)
			log.Printf("Error inserting user: %v\n", err)
			return
		}

		// Send verification email
		sendVerificationEmail(email, verificationToken)

		// Registration successful message
		fmt.Fprintln(w, "Registration successful! Please check your email to verify your account.")
	}
}

// loginHandler handles both GET and POST requests for the login form
func loginHandler(w http.ResponseWriter, r *http.Request) {
	// If the method is GET, serve the login page with an empty error message
	if r.Method == http.MethodGet {
		// Get the success message from the query parameters
		message := r.URL.Query().Get("message")
		// Parse the login template
		tmpl, err := template.ParseFiles("login.html")
		if err != nil {
			// If there is an error in parsing, log the error and return an internal server error
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		// Serve the login page with an empty error message or success message when user updates profile
		tmpl.Execute(w, struct {
			ErrorMessage string
			Message      string
		}{ErrorMessage: "", Message: message})
		return
	}

	// If the method is POST, handle form submission
	if r.Method == http.MethodPost {
		// Retrieve user input (email and password) from the form
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Hash the user-provided password for comparison with the stored hash
		passwordHash := hashPassword(password)

		// Declare variables to store user information retrieved from the database
		var username string
		var userId int
		var storedPasswordHash string
		var isVerified bool

		// Query the database to retrieve the user data based on the provided email
		err := userdb.QueryRow("SELECT id, username, password_hash, is_verified FROM User WHERE email = ?", email).
			Scan(&userId, &username, &storedPasswordHash, &isVerified)
		if err == sql.ErrNoRows {
			log.Println("No user found with email:", email)
		} else if err != nil {
			log.Printf("Database error: %v\n", err)
		} else {
			log.Println("User found:", username, "Stored Hash:", storedPasswordHash)
		}
		// If no user is found or if the password hashes do not match, send an error message
		if err == sql.ErrNoRows || passwordHash != storedPasswordHash {
			// Parse the login template again and display an error message
			tmpl, err := template.ParseFiles("login.html")
			if err != nil {
				log.Printf("Template parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			// Pass error message to the template (invalid email or password)
			tmpl.Execute(w, struct {
				ErrorMessage string
				Message      string
			}{ErrorMessage: "Invalid email or password", Message: ""})
			log.Println("Handling login form submission")

			return
		}

		// If the user is not verified, show an error message to verify the email first
		if !isVerified {
			tmpl, err := template.ParseFiles("login.html")
			if err != nil {
				log.Printf("Template parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			// Pass error message to the template (email not verified)
			tmpl.Execute(w, struct {
				ErrorMessage string
			}{ErrorMessage: "Please verify your email first."})
			return
		} else if err != nil {
			// If there is a database error (other than no rows found), log and send internal server error
			log.Printf("Database error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// If login is successful, save user details in the session
		session, _ := store.Get(r, "user-session")
		session.Values["username"] = username // Store the username in the session
		session.Values["loggedIn"] = true     // Mark the user as logged in
		session.Values["UserID"] = userId     // Store the user's ID in the session

		// Debug log to verify the session values after login
		log.Printf("Session values after login: %v", session.Values)

		// Save the session data
		err = session.Save(r, w)
		if err != nil {
			// If there is an error saving the session, log and return internal server error
			log.Printf("Error saving session: %v", err)
			http.Error(w, "Failed to save session", http.StatusInternalServerError)
			return
		}

		// Log the successful login event
		log.Printf("User logged in: %s with Membership Tier ID: %d and user id: %d \n", username, userId)

		// Redirect the user to the homepage or dashboard after successful login
		http.Redirect(w, r, "/home", http.StatusSeeOther)
	}
}

// homeHandler renders the home page after verifying if the user is logged in
func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Retrieve session data
	session, _ := store.Get(r, "user-session")
	log.Printf("Session values after login: %v", session.Values)

	// Check if the user is logged in
	loggedIn, _ := session.Values["loggedIn"].(bool)
	username, _ := session.Values["username"].(string)

	// If user is not logged in, redirect to login page
	if !loggedIn {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Parse and render the home page template
	tmpl, err := template.ParseFiles("home.html")
	if err != nil {
		// If there is an error parsing the template, log it and return an internal server error
		log.Printf("Template parsing error: %v\n", err)
		http.Error(w, "Internal server error.", http.StatusInternalServerError)
		return
	}

	// Execute the template with user data (login status, username, and membership tier)
	tmpl.Execute(w, struct {
		isLoggedIn     bool
		Username       string
		MembershipTier string
	}{
		isLoggedIn: loggedIn,
		Username:   username,
	})

	// Send a success message as a JSON response (for any possible API integration)
	response := struct {
		Message string `json:"message"`
	}{"Login successful"}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// logoutHandler logs the user out by clearing the session and redirecting to the login page
func logoutHandler(w http.ResponseWriter, r *http.Request) {
	// Retrieve session data
	session, _ := store.Get(r, "user-session")

	// Clear the session values (logout the user)
	session.Values["loggedIn"] = false
	session.Values["username"] = nil
	session.Values["UserID"] = nil

	// Save the session changes
	session.Save(r, w)

	// Redirect the user to the login page after logging out
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// Helper function to render error messages
func renderError(w http.ResponseWriter, message string) {
	tmpl, _ := template.ParseFiles("register.html")
	tmpl.Execute(w, struct {
		ErrorMessage string
	}{ErrorMessage: message})
}

// Assessment Service not supposed to be in UserService, only here for testing - DONT TOUCH
func assessmentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		// Query the assessment details
		rows, err := userdb.Query("SELECT AssessmentID, Description, Type FROM Assessment")
		if err != nil {
			log.Printf("Database error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		// Define a slice to hold the results
		var assessments []struct {
			AssessmentID int
			Description  string
			Type         string
		}

		// Loop through all rows and append them to the assessments slice
		for rows.Next() {
			var assessment struct {
				AssessmentID int
				Description  string
				Type         string
			}
			err := rows.Scan(&assessment.AssessmentID, &assessment.Description, &assessment.Type)
			if err != nil {
				log.Printf("Row scan error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			assessments = append(assessments, assessment)
		}
		if err := rows.Err(); err != nil {
			log.Printf("Row iteration error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// Parse the assessment template
		tmpl, err := template.ParseFiles("assessment.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// Serve the assessment page with the assessments data
		tmpl.Execute(w, struct {
			Assessments []struct {
				AssessmentID int
				Description  string
				Type         string
			}
		}{
			Assessments: assessments,
		})
		return
	}
}

// Assessment Result Service not supposed to be in UserService, only here for testing - DONT TOUCH
func assessmentResultHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		session, _ := store.Get(r, "user-session")
		userID, _ := session.Values["UserID"].(int) // retrieve user ID from session

		// Debugging: Log the retrieved userID from session
		fmt.Printf("UserID retrieved from session: %s\n", userID)

		// Parse the form first (this is required to read form data)
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Error parsing form", http.StatusInternalServerError)
			return
		}

		// Get all the assessment IDs from the form (this should be an array)
		assessmentIDs := r.Form["assessment_id[]"]

		// Debugging: Log the number of assessment IDs
		fmt.Printf("Number of assessment IDs: %d\n", len(assessmentIDs))

		// Get the current date and time for the DateAdded field
		dateAdded := time.Now()

		// If no assessments are present in the form, return an error
		if len(assessmentIDs) == 0 {
			http.Error(w, "No assessments found", http.StatusBadRequest)
			return
		}

		// Loop through each assessment ID and rating
		for _, assessmentID := range assessmentIDs {
			// Generate the dynamic name for the rating input based on the assessment ID
			ratingName := "rating_" + assessmentID
			rating := r.FormValue(ratingName)

			// Debugging: Log the rating retrieved for each assessment
			fmt.Printf("Retrieved rating for assessment ID %s: %s\n", assessmentID, rating)

			// Parse the scale to an integer (rating)
			scaleInt, err := strconv.Atoi(rating)
			if err != nil || scaleInt < 1 || scaleInt > 10 {
				fmt.Printf("Invalid rating value for assessment ID %s: %s\n", assessmentID, rating)
				http.Error(w, "Invalid rating scale", http.StatusBadRequest)
				return
			}

			// Debugging: Log the values before inserting
			fmt.Printf("Inserting: UserID = %s, AssessmentID = %s, Scale = %d, DateAdded = %s\n", userID, assessmentID, scaleInt, dateAdded)

			// Prepare and execute the insert query for each assessment result
			query := `INSERT INTO AssessmentResult (UserID, AssessmentID, Scale, DateAdded)
                      VALUES (?, ?, ?, ?)`
			_, err = userdb.Exec(query, userID, assessmentID, scaleInt, dateAdded)

			// Debugging: Check if the query was successful
			if err != nil {
				fmt.Printf("Failed to insert assessment result for AssessmentID %s: %v\n", assessmentID, err)
				http.Error(w, fmt.Sprintf("Failed to insert assessment result for AssessmentID %s", assessmentID), http.StatusInternalServerError)
				return
			}

			// Debugging: Log success for each insert
			fmt.Printf("Successfully inserted result for AssessmentID %s\n", assessmentID)
		}

		// Debugging: Log successful redirection
		fmt.Println("All assessments inserted successfully. Redirecting to home.")
		http.Redirect(w, r, "/home", http.StatusSeeOther)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// Assessment History not supposed to be in UserService, only here for testing - DONT TOUCH
func assessmentHistoryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		session, _ := store.Get(r, "user-session")
		userID, _ := session.Values["UserID"].(int) // retrieve user ID from session

		query := "SELECT AssessmentResultID, UserID, AssessmentID, Scale, DateAdded FROM AssessmentResult WHERE UserID = ?"

		rows, err := userdb.Query(query, userID) // Pass userID as a parameter to the query
		if err != nil {
			log.Printf("Database error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		// Define a slice to hold the results
		var assessmentResults []struct {
			AssessmentResultID int
			UserID             int
			AssessmentID       string
			Scale              int
			DateAdded          time.Time // Use time.Time directly
		}

		// Loop through all rows and append them to the assessments slice
		for rows.Next() {
			var AssessmentResult struct {
				AssessmentResultID int
				UserID             int
				AssessmentID       string
				Scale              int
				DateAdded          time.Time // Use time.Time directly
			}

			var dateAddedRaw []byte // Raw byte slice for DateAdded

			err := rows.Scan(&AssessmentResult.AssessmentResultID, &AssessmentResult.UserID, &AssessmentResult.AssessmentID, &AssessmentResult.Scale, &dateAddedRaw)
			if err != nil {
				log.Printf("Row scan error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}

			// Convert the raw byte slice to time.Time (adjusting for your format)
			parsedTime, err := time.Parse("2006-01-02 15:04:05", string(dateAddedRaw)) // Adjust format to "YYYY-MM-DD HH:MM:SS"
			if err != nil {
				log.Printf("Date parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}

			AssessmentResult.DateAdded = parsedTime
			assessmentResults = append(assessmentResults, AssessmentResult)
		}

		if err := rows.Err(); err != nil {
			log.Printf("Row iteration error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// Parse the assessment template
		tmpl, err := template.ParseFiles("assessmenthistory.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// Serve the assessment page with the assessments data
		tmpl.Execute(w, struct {
			AssessmentResults []struct {
				AssessmentResultID int
				UserID             int
				AssessmentID       string
				Scale              int
				DateAdded          time.Time
			}
		}{
			AssessmentResults: assessmentResults,
		})
		return
	}
}
