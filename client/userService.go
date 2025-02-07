package controller

import (
	model "CNADAssignment2_T03_Team3/server"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/smtp"
	"net/url"
	"regexp"

	"github.com/gorilla/sessions"
)

// encodeCookie safely encodes a string to base64 format for secure usage in cookies.
func encodeCookie(value string) string {
	return base64.URLEncoding.EncodeToString([]byte(value))
}

// decodeCookie decodes a base64-encoded cookie value.
func decodeCookie(value string) (string, error) {
	decoded, err := base64.URLEncoding.DecodeString(value)
	return string(decoded), err
}
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("view/index.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
	}
}

// Hash password
func hashPassword(password string) string {
	hash := sha256.New()
	hash.Write([]byte(password))
	return hex.EncodeToString(hash.Sum(nil))
}

// Generate verification token with expiry
func generateVerificationToken() string {
	token := make([]byte, 32)
	_, err := rand.Reader.Read(token)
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

// Send password reset email
func sendResetPasswordEmail(email, token string) {
	log.Printf("Sending password reset email to %s with token: %s\n", email, token)
	link := fmt.Sprintf("http://localhost:8080/resetPassword?token=%s", token)
	message := fmt.Sprintf("Subject: Password Reset\n\nClick on the following link to reset your password: %s", link)

	senderEmail := "frostreact@gmail.com"
	senderPassword := "opwaivxpbyzdzdgo" // Password retrieved from app password
	smtpServer := "smtp.gmail.com"
	smtpPort := "587"

	auth := smtp.PlainAuth("", senderEmail, senderPassword, smtpServer)

	err := smtp.SendMail(
		smtpServer+":"+smtpPort,
		auth,
		senderEmail,
		[]string{email},
		[]byte(message),
	)

	if err != nil {
		log.Printf("Error sending email: %v\n", err)
	} else {
		log.Printf("Sent reset password email to %s\n", email)
	}
}

// Verify Handler
func VerifyHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	token := r.URL.Query().Get("token")
	log.Printf("Token from URL: %s", token)

	// Get user ID by token
	userID, err := model.GetUserIDByToken(db, token)
	if err != nil {
		http.Error(w, "Invalid token", http.StatusBadRequest)
		return
	}

	// Mark user as verified
	err = model.MarkUserAsVerified(db, userID)
	if err != nil {
		http.Error(w, "Error verifying user", http.StatusInternalServerError)
		return
	}

	// Render the verification success page
	tmpl, err := template.ParseFiles("view/verify.html")
	if err != nil {
		log.Printf("Template parsing error: %v\n", err)
		http.Error(w, "Internal server error.", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, struct {
		Message string
	}{Message: "Your email has been successfully verified! You can now log in."})
}

// resend verification token
func ResendVerificationHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	email := r.FormValue("email")

	// Get user details by email
	userID, isVerified, err := model.GetUserByEmail(db, email)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	if isVerified {
		http.Error(w, "User already verified", http.StatusBadRequest)
		return
	}

	// Generate new token
	newToken := generateVerificationToken()

	// Update the verification token
	err = model.UpdateVerificationToken(db, userID, newToken)
	if err != nil {
		http.Error(w, "Failed to update token", http.StatusInternalServerError)
		return
	}

	sendVerificationEmail(email, newToken)
	fmt.Fprintln(w, "New verification email sent.")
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

// registerHandler handles both GET and POST requests for user registration
func RegisterHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// If the method is GET, serve the registration page
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("view/register.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, struct {
			ErrorMessage string
		}{ErrorMessage: ""})
		return
	}

	// Handle POST request for form submission
	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		email := r.FormValue("email")
		dob := r.FormValue("dob")
		contact := r.FormValue("contact")
		password := r.FormValue("password")
		log.Printf("Received registration data: username=%s, email=%s, dob=%s, contact=%s", username, email, dob, contact)

		// Check if user exists
		existingID, isVerified, err := model.CheckIfUserExists(db, email)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}

		if existingID != 0 { // User exists
			if isVerified {
				renderError(w, "Email is already registered and verified.")
				return
			}

			// Resend verification email
			newToken := generateVerificationToken()
			err := model.UpdateVerificationToken(db, existingID, newToken)
			if err != nil {
				http.Error(w, "Failed to update token", http.StatusInternalServerError)
				return
			}
			sendVerificationEmail(email, newToken)
			fmt.Fprintln(w, "Verification email resent.")
			return
		}

		// Check if username is taken
		usernameExists, err := model.CheckIfUsernameExists(db, username)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if usernameExists {
			renderError(w, "Username is already taken.")
			return
		}

		// Check if email is already registered
		emailExists, err := model.CheckIfEmailExists(db, email)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if emailExists {
			renderError(w, "Email is already in use.")
			return
		}

		// Validate email format
		if !isValidEmail(email) {
			renderError(w, "Invalid email format.")
			return
		}

		// Check if contact number is already registered
		contactExists, err := model.CheckIfContactExists(db, contact)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if contactExists {
			renderError(w, "Contact number is already registered.")
			return
		}

		// Validate password length
		if !isValidPassword(password) {
			renderError(w, "Password must be at least 8 characters long.")
			return
		}

		// Register the new user
		hashedPassword := hashPassword(password)
		token := generateVerificationToken()
		err = model.RegisterUser(db, username, dob, email, contact, hashedPassword, token)
		if err != nil {
			http.Error(w, "Failed to register user", http.StatusInternalServerError)
			return
		}

		sendVerificationEmail(email, token)
		fmt.Fprintln(w, "Registration successful! Please check your email to verify your account.")
	}
}

// loginHandler handles both GET and POST requests for the login form
// LoginHandler handles user login
func LoginHandler(w http.ResponseWriter, r *http.Request, db *sql.DB, store *sessions.CookieStore) {
	if r.Method == http.MethodGet {
		message := r.URL.Query().Get("message")
		tmpl, err := template.ParseFiles("view/login.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, struct {
			ErrorMessage string
			Message      string
		}{ErrorMessage: "", Message: message})
		return
	}

	if r.Method == http.MethodPost {
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Retrieve user details from the database
		userID, username, storedPasswordHash, isVerified, err := model.LoginUserByEmail(db, email)
		if err != nil {
			log.Printf("Database error: %v\n", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Validate login credentials
		if userID == 0 || hashPassword(password) != storedPasswordHash {
			tmpl, err := template.ParseFiles("view/login.html")
			if err != nil {
				log.Printf("Template parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			tmpl.Execute(w, struct {
				ErrorMessage string
				Message      string
			}{ErrorMessage: "Invalid email or password", Message: ""})
			log.Println("Invalid login attempt")
			return
		}

		if !isVerified {
			tmpl, err := template.ParseFiles("view/login.html")
			if err != nil {
				log.Printf("Template parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			tmpl.Execute(w, struct {
				ErrorMessage string
			}{ErrorMessage: "Please verify your email first."})
			return
		}

		// Save user details in the session
		session, _ := store.Get(r, "user-session")
		session.Values["username"] = username
		session.Values["loggedIn"] = true
		session.Values["UserID"] = userID

		err = session.Save(r, w)
		if err != nil {
			log.Printf("Error saving session: %v", err)
			http.Error(w, "Failed to save session", http.StatusInternalServerError)
			return
		}

		log.Printf("User logged in: %s with user ID: %d", username, userID)
		http.Redirect(w, r, "/home", http.StatusSeeOther)
	}
}

// homeHandler renders the home page after verifying if the user is logged in
func HomeHandler(w http.ResponseWriter, r *http.Request, store *sessions.CookieStore) {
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
	tmpl, err := template.ParseFiles("view/home.html")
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
func LogoutHandler(w http.ResponseWriter, r *http.Request, store *sessions.CookieStore) {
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
	tmpl, _ := template.ParseFiles("view/register.html")
	tmpl.Execute(w, struct {
		ErrorMessage string
	}{ErrorMessage: message})
}

func ProfileHandler(w http.ResponseWriter, r *http.Request, db *sql.DB, store *sessions.CookieStore) {
	session, _ := store.Get(r, "user-session")
	loggedIn, _ := session.Values["loggedIn"].(bool)
	username, _ := session.Values["username"].(string)

	if !loggedIn {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	type ProfileData struct {
		Username     string
		Email        string
		DateOfBirth  string
		ContactNo    string
		ErrorMessage string
		Message      string
	}

	if r.Method == http.MethodGet {
		user, err := model.GetUserByUsername(db, username)
		if err != nil {
			log.Printf("Error fetching user details: %v", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		tmpl, err := template.ParseFiles("view/profile.html")
		if err != nil {
			log.Printf("Template parsing error: %v", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, ProfileData{
			Username:     user.Username,
			Email:        user.Email,
			DateOfBirth:  user.DateOfBirth,
			ContactNo:    user.ContactNo,
			ErrorMessage: "",
			Message:      "",
		})
	} else if r.Method == http.MethodPost {
		newUsername := r.FormValue("username")
		newEmail := r.FormValue("email")
		newPassword := r.FormValue("password")
		newContactNo := r.FormValue("contactNo")

		if !isValidEmail(newEmail) {
			tmpl, _ := template.ParseFiles("view/profile.html")
			tmpl.Execute(w, ProfileData{
				Username:     newUsername,
				Email:        newEmail,
				ContactNo:    newContactNo,
				ErrorMessage: "Invalid email address.",
				Message:      "",
			})
			return
		}

		if newPassword != "" && !isValidPassword(newPassword) {
			tmpl, _ := template.ParseFiles("view/profile.html")
			tmpl.Execute(w, ProfileData{
				Username:     username,
				Email:        newEmail,
				ContactNo:    newContactNo,
				ErrorMessage: "New password must be at least 8 characters long.",
				Message:      "",
			})
			return
		}

		// Check if new username is already taken
		if newUsername != username {
			taken, err := model.IsUsernameTaken(db, newUsername)
			if err != nil {
				log.Printf("Error checking username availability: %v", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			if taken {
				tmpl, _ := template.ParseFiles("view/profile.html")
				tmpl.Execute(w, ProfileData{
					Username:     username,
					Email:        newEmail,
					ContactNo:    newContactNo,
					ErrorMessage: "Username already taken.",
					Message:      "",
				})
				return
			}
		}

		// Hash password if provided
		var passwordHash string
		if newPassword != "" {
			passwordHash = hashPassword(newPassword)
		}

		err := model.UpdateUser(db, username, newUsername, newEmail, passwordHash)
		if err != nil {
			log.Printf("Error updating user profile: %v", err)
			http.Error(w, "Failed to update profile. Please try again.", http.StatusInternalServerError)
			return
		}

		// Invalidate session and redirect
		session.Options.MaxAge = -1
		session.Save(r, w)
		http.Redirect(w, r, "/login?message=Profile updated successfully. Please log in again.", http.StatusSeeOther)
	}
}

// Forgot Password Handler
func ForgotPasswordHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("view/forgotPassword.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		email := r.FormValue("email")

		// Get user ID
		userID, err := model.GetUserIDByEmail(db, email)
		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		if userID == 0 {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}

		// Generate reset token
		resetToken := generateVerificationToken()
		err = model.UpdateResetToken(db, userID, resetToken)
		if err != nil {
			http.Error(w, "Failed to generate reset token", http.StatusInternalServerError)
			return
		}

		// Send reset password email
		sendResetPasswordEmail(email, resetToken)
		fmt.Fprintln(w, "Password reset email sent.")
	}
}

// Reset Password Handler
func ResetPasswordHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	log.Printf("Incoming request: %s %s", r.Method, r.URL.Path)

	token := r.URL.Query().Get("token")
	if token == "" {
		token = r.FormValue("token") // Retrieve from form if not in URL
	}
	token, err := url.QueryUnescape(token)
	if err != nil {
		log.Printf("Token decoding error: %v\n", err)
		http.Error(w, "Invalid token", http.StatusBadRequest)
		return
	}

	// Get user ID by reset token
	userID, err := model.GetUserIDByResetToken(db, token)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	if userID == 0 {
		http.Error(w, "Invalid or expired token", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("view/resetPassword.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, struct{ Token string }{Token: token})
		return
	}

	if r.Method == http.MethodPost {
		newPassword := r.FormValue("new-password")
		hashedPassword := hashPassword(newPassword)

		// Update password in database
		err = model.ResetPassword(db, userID, hashedPassword)
		if err != nil {
			http.Error(w, "Failed to reset password", http.StatusInternalServerError)
			return
		}

		fmt.Fprintln(w, "Password has been successfully reset.")
	}
}

// jesiah ended
