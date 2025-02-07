package controller

import (
	model "CNADAssignment2_T03_Team3/server"
	"database/sql"
	"encoding/base64"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"net/smtp"
	"strconv"
	"strings"

	"golang.org/x/crypto/bcrypt"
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

// RegisterHandler handles user registration by validating form inputs, saving the user, and sending a verification email.
func RegisterHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Parse the registration form template
	tmpl, err := template.ParseFiles("view/register.html")
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodGet {
		tmpl.Execute(w, nil)
		return
	}

	// Handle POST registration
	var newUser model.User
	newUser.Username = r.FormValue("username")
	newUser.Email = strings.TrimSpace(r.FormValue("email"))
	newUser.ContactNo = r.FormValue("contact")
	newUser.PasswordHash = r.FormValue("password")
	newUser.DateOfBirth = r.FormValue("dob") // Ensure correct date format
	newUser.IsVerified = false               // Default to false
	newUser.VerificationToken = generateVerificationToken()

	// Validate form inputs
	if newUser.Username == "" || newUser.Email == "" || newUser.ContactNo == "" || newUser.PasswordHash == "" || newUser.DateOfBirth == "" {
		tmpl.Execute(w, map[string]interface{}{"Error": "All fields are required"})
		return
	}

	// Save the new user to the database
	err = model.CreateUser(db, newUser)
	if err != nil {
		tmpl.Execute(w, map[string]interface{}{"Error": "Failed to register user"})
		return
	}

	// Send verification email
	sendVerificationEmail(newUser.Email, newUser.VerificationToken)

	// Render success message
	tmpl.Execute(w, map[string]interface{}{
		"Success": "Registration successful! Please check your email to verify your account.",
	})
}

// generateVerificationToken creates a random 32-character token for email verification.
func generateVerificationToken() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	token := make([]byte, 32)
	for i := range token {
		token[i] = charset[rand.Intn(len(charset))]
	}
	return string(token)
}

// sendVerificationEmail sends a verification email with a unique token
func sendVerificationEmail(email, token string) {
	log.Printf("Simulating email sending to %s with token: %s\n", email, token)
	// Generate the verification link
	link := fmt.Sprintf("http://localhost:5001/verify?token=%s", token)

	// Construct the message
	message := fmt.Sprintf("Subject: Email Verification\n\nClick on the following link to verify your email: %s", link)

	senderEmail := "npcarrental@outlook.com"
	senderPassword := "lerasdnxqcfbkxhi"
	smtpServer := "smtp.office365.com"
	smtpPort := "587"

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

// VerifyHandler validates the token from the verification email and updates the user's status to "Verified".
func VerifyHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {

	// Get the verification token from the URL query parameters
	token := r.URL.Query().Get("token")
	if token == "" {
		log.Println("No token provided in the request")
		http.Error(w, "Invalid verification link.", http.StatusBadRequest)
		return
	}

	log.Printf("Received token for verification: %s", token)

	// Verify the token in the database
	err := model.VerifyUserByToken(db, token)
	if err != nil {
		if err == sql.ErrNoRows {
			// Token is invalid or expired
			log.Println("Invalid or expired token:", token)
			http.Error(w, "Invalid or expired verification link.", http.StatusBadRequest)
		} else {
			// Internal database error
			log.Printf("Error verifying token in database: %v", err)
			http.Error(w, "Failed to verify account.", http.StatusInternalServerError)
		}
		return
	}

	log.Printf("Token %s successfully verified.", token)
	// Redirect the user to the login page upon successful verification
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// LoginHandler handles user login by validating credentials and starting a session.
func LoginHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	tmpl, err := template.ParseFiles("view/login.html")
	if err != nil {
		http.Error(w, "Internal server error login handler", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodGet {
		tmpl.Execute(w, nil)
		return
	}

	// Handle POST login
	var loginUser model.User
	loginUser.Email = strings.TrimSpace(r.FormValue("email"))
	loginUser.PasswordHash = r.FormValue("password")

	user, passwordHash, err := model.GetUserByEmailOrPhone(db, loginUser.Email, "")
	if err != nil {
		tmpl.Execute(w, map[string]interface{}{"Error": "Invalid credentials"})
		return
	}

	// Check if the registration status is 'Verified'
	if !user.IsVerified {
		tmpl.Execute(w, map[string]interface{}{
			"Error": "Your account has not been verified. Please check your email to verify your account.",
		})
		return
	}

	// Compare the password hash
	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(loginUser.PasswordHash)) != nil {
		tmpl.Execute(w, map[string]interface{}{"Error": "Invalid credentials"})
		return
	}

	// Set session cookie
	cookie := &http.Cookie{
		Name:     "user_id",
		Value:    encodeCookie(strconv.Itoa(user.ID)),
		Path:     "/",
		HttpOnly: true,
	}
	http.SetCookie(w, cookie)

	http.Redirect(w, r, "/landing", http.StatusSeeOther)
}

// LandingHandler serves the landing page with user details
func LandingHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	tmpl, err := template.ParseFiles("view/landing.html")
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Retrieve user_id cookie
	cookie, err := r.Cookie("user_id")
	if err != nil || cookie.Value == "" {
		log.Println("Session error: user_id cookie not found")
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Decode and validate user ID from cookie
	userIDStr, err := decodeCookie(cookie.Value) // Step 1: Decode cookie (returns string)
	if err != nil {
		log.Println("Invalid user_id cookie:", err)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Step 2: Convert userID from string to int
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		log.Println("Failed to convert user_id to int:", err)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Fetch user details using correct `userID`
	user, err := model.GetUserByID(db, userID) //
	if err != nil {
		log.Println("Error fetching user details:", err)
		http.Error(w, "Failed to retrieve user details", http.StatusInternalServerError)
		return
	}

	// Render the landing page template with user data
	err = tmpl.Execute(w, map[string]interface{}{
		"User": user,
	})
	if err != nil {
		log.Println("Error rendering landing page template:", err)
		http.Error(w, "Failed to render landing page", http.StatusInternalServerError)
		return
	}
}

// DetailsHandler serves the user profile page
func DetailsHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	tmpl, err := template.ParseFiles("view/details.html")
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Retrieve and decode user_id from the cookie
	cookie, err := r.Cookie("user_id")
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Log the user_id for debugging
	log.Println("Retrieved user_id from cookie:", cookie.Value)

	// Decode and validate user ID from cookie
	userIDStr, err := decodeCookie(cookie.Value) // Step 1: Decode cookie (returns string)
	if err != nil {
		log.Println("Invalid user_id cookie:", err)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Step 2: Convert userID from string to int
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		log.Println("Failed to convert user_id to int:", err)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	// Fetch user details
	user, err := model.GetUserByID(db, userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	log.Printf("Retrieved User Data: %+v\n", user) // Debug log

	// Pass user data to the template
	data := map[string]interface{}{
		"User": user,
	}

	tmpl.Execute(w, data)
}

// UpdateDetailsHandler handles updating the user profile
func UpdateDetailsHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	tmpl, err := template.ParseFiles("view/update_details.html")
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Retrieve and decode user_id from the cookie
	cookie, err := r.Cookie("user_id")
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	// Decode and validate user ID from cookie
	userIDStr, err := decodeCookie(cookie.Value) // Step 1: Decode cookie (returns string)
	if err != nil {
		log.Println("Invalid user_id cookie:", err)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Step 2: Convert userID from string to int
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		log.Println("Failed to convert user_id to int:", err)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if r.Method == http.MethodGet {
		user, err := model.GetUserByID(db, userID)
		if err != nil {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		tmpl.Execute(w, map[string]interface{}{"User": user})
		return
	}

	// Handle POST request to update user details
	var updatedUser model.User
	updatedUser.Username = r.FormValue("username")
	updatedUser.Email = strings.TrimSpace(r.FormValue("email"))
	updatedUser.ContactNo = r.FormValue("contact")
	updatedUser.DateOfBirth = r.FormValue("dob")
	passwordHash := r.FormValue("password")

	// Update the user's profile in the database
	err = model.UpdateUserProfile(db, userID, updatedUser, passwordHash)
	if err != nil {
		tmpl.Execute(w, map[string]interface{}{"Error": "Failed to update profile"})
		return
	}

	// Render success message and redirect to profile page
	tmpl.Execute(w, map[string]interface{}{"Success": "Profile updated successfully"})
	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

// LogoutHandler clears the user session and redirects to the login page.
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// Log the logout event
	log.Println("Processing logout request")

	// Clear the user_id cookie
	http.SetCookie(w, &http.Cookie{
		Name:   "user_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	// Optionally, log the successful logout
	log.Println("User logged out successfully. Redirecting to login page...")

	// Redirect to the login page
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
