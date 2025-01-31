package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"net/smtp"
	"regexp"
	"text/template"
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
	senderPassword := "pkgrjdjeoctevvmv"  //password retrieved from app password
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
	err := userdb.QueryRow("SELECT id FROM users WHERE verification_token = ?", token).Scan(&userID)
	if err != nil {
		http.Error(w, "Invalid or expired token", http.StatusBadRequest)
		return
	}

	// Mark the user as verified
	_, err = userdb.Exec("UPDATE users SET is_verified = TRUE WHERE id = ?", userID)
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
		password := r.FormValue("password")
		log.Printf("Received registration data: username=%s, email=%s", username, email)

		// Check if the username already exists in the database
		var existingUsername string
		err := userdb.QueryRow("SELECT username FROM users WHERE username = ?", username).Scan(&existingUsername)
		if err != sql.ErrNoRows {
			// If the username exists, send an error message to the template
			tmpl, err := template.ParseFiles("register.html")
			if err != nil {
				log.Printf("Template parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			// Pass error message to the template
			tmpl.Execute(w, struct {
				ErrorMessage string
			}{ErrorMessage: "Username is already taken. Please try another one."})
			return
		}

		// Check if the email already exists in the database
		var existingEmail string
		err = userdb.QueryRow("SELECT email FROM users WHERE email = ?", email).Scan(&existingEmail)
		if err != sql.ErrNoRows {
			// If the email exists, send an error message to the template
			tmpl, err := template.ParseFiles("register.html")
			if err != nil {
				log.Printf("Template parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			// Pass error message to the template
			tmpl.Execute(w, struct {
				ErrorMessage string
			}{ErrorMessage: "Email is already in use. Please try another one."})
			return
		} else if !isValidEmail(email) {
			// Render the registration page with an error message for invalid email format
			tmpl, err := template.ParseFiles("register.html")
			if err != nil {
				log.Printf("Template parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			tmpl.Execute(w, struct {
				ErrorMessage string
			}{ErrorMessage: "Invalid email format."})
			return
		}

		// Check if the password meets the required length (8 characters or more)
		if !isValidPassword(password) {
			// Render the registration page with an error message for password length
			tmpl, err := template.ParseFiles("register.html")
			if err != nil {
				log.Printf("Template parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			tmpl.Execute(w, struct {
				ErrorMessage string
			}{ErrorMessage: "Password needs to be at least 8 characters long."})
			return
		}

		// Hash the password before storing it in the database for security
		passwordHash := hashPassword(password)
		log.Println("Password hashed successfully")

		// Generate a unique verification token for email verification
		verificationToken := generateVerificationToken()
		log.Printf("Generated verification token: %s", verificationToken)

		// Insert the user details into the database (username, email, hashed password, and verification token)
		_, err = userdb.Exec("INSERT INTO users (username, email, password_hash, verification_token) VALUES (?, ?, ?, ?)",
			username, email, passwordHash, verificationToken)
		if err != nil {
			// If there's an error inserting into the database, return an error response
			http.Error(w, "Failed to register user. Please try again.", http.StatusInternalServerError)
			log.Printf("Error inserting user: %v\n", err)
			return
		}

		// Send a verification email to the user with the verification token
		sendVerificationEmail(email, verificationToken)

		// Registration is successful, inform the user and prompt them to check their email for verification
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
		var membershipTierID, userId int
		var storedPasswordHash string
		var isVerified bool

		// Query the database to retrieve the user data based on the provided email
		err := userdb.QueryRow("SELECT id, username, membership_tier_id, password_hash, is_verified FROM users WHERE email = ?", email).
			Scan(&userId, &username, &membershipTierID, &storedPasswordHash, &isVerified)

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
		log.Printf("User logged in: %s with Membership Tier ID: %d and user id: %d \n", username, membershipTierID, userId)

		// Redirect the user to the homepage or dashboard after successful login
		http.Redirect(w, r, "/home", http.StatusSeeOther)
	}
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
