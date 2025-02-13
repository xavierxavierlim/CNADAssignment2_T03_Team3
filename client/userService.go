package controller

import (
	model "CNADAssignment2_T03_Team3/server"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/smtp"
	"net/url"
	"regexp"
	"strconv"
	"time"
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

// render the index page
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
func sendVerificationEmail(email, token string) error {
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
		return err
	}

	log.Printf("Sent email to %s with verification link: %s\n", email, link)
	return nil
}

// Send password reset email
func sendResetPasswordEmail(email, token string) {
	log.Printf("Sending password reset email to %s with token: %s\n", email, token)
	link := fmt.Sprintf("http://localhost:8080/resetPassword?token=%s", token)
	message := fmt.Sprintf("Subject: Password Reset\n\nClick on the following link to reset your password: %s", link)

	senderEmail := "frostreact@gmail.com" //sender email
	senderPassword := "opwaivxpbyzdzdgo"  // Password retrieved from app password
	smtpServer := "smtp.gmail.com"
	smtpPort := "587" // Gmail's SMTP port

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

// validate email address when user registers
func isValidEmail(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}

// validate password when user registers
func isValidPassword(password string) bool {
	return len(password) >= 8 // Add more complexity checks if needed
}

// isValidContact checks if the contact number contains exactly 8 digits
func isValidContact(contact string) bool {
	re := regexp.MustCompile(`^\d{8}$`) // Matches exactly 8 digits
	return re.MatchString(contact)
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
			log.Printf("Database error in CheckIfUserExists: %v\n", err) // Log exact error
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
			if sendVerificationEmail(email, newToken) != nil { // Check if sending email failed
				log.Printf("Error sending email: %v\n", err) // Log the error

				// Render email error page
				tmpl, err := template.ParseFiles("view/emailError.html")
				if err != nil {
					log.Printf("Template parsing error: %v\n", err)
					http.Error(w, "Internal server error.", http.StatusInternalServerError)
					return
				}
				tmpl.Execute(w, nil)
				return
			}
			// Render success page
			tmpl, err := template.ParseFiles("view/registerSuccess.html")
			if err != nil {
				log.Printf("Template parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			tmpl.Execute(w, nil)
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
		// Validate contact number (must be exactly 8 digits)
		if !isValidContact(contact) {
			renderError(w, "Invalid contact number. It must be exactly 8 digits and contain only numbers.")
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
		// Send verification email and check for errors
		if sendVerificationEmail(email, token) != nil {
			// Render email error page
			tmpl, err := template.ParseFiles("view/emailError.html")
			if err != nil {
				log.Printf("Template parsing error: %v\n", err)
				http.Error(w, "Internal server error.", http.StatusInternalServerError)
				return
			}
			tmpl.Execute(w, nil)
			return
		}
		// Render success page
		tmpl, err := template.ParseFiles("view/registerSuccess.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	}
}

// render  register success page
func RegisterSuccessHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("view/registerSuccess.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
	}
}

// loginHandler handles both GET and POST requests for the login form
func LoginHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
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
			tmpl, _ := template.ParseFiles("view/login.html")
			tmpl.Execute(w, struct {
				ErrorMessage string
				Message      string
			}{ErrorMessage: "Invalid email or password", Message: ""})
			return
		}
		//if user has registered but has not verified by token
		if !isVerified {
			tmpl, _ := template.ParseFiles("view/login.html")
			tmpl.Execute(w, struct {
				ErrorMessage string
				Message      string
			}{ErrorMessage: "Please verify your email first.", Message: ""})
			return
		}

		// **Set Cookies for User Authentication**
		http.SetCookie(w, &http.Cookie{
			Name:     "username",
			Value:    encodeCookie(username),
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
		})

		http.SetCookie(w, &http.Cookie{
			Name:     "userID",
			Value:    encodeCookie(fmt.Sprintf("%d", userID)),
			Path:     "/",
			HttpOnly: true,
			Secure:   true,
			SameSite: http.SameSiteLaxMode,
		})

		log.Printf("User logged in: %s with user ID: %d", username, userID)
		http.Redirect(w, r, "/home", http.StatusSeeOther)
	}
}

// homeHandler renders the home page after verifying if the user is logged in
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("userID")
	if err != nil || cookie.Value == "" {
		log.Println("Error retrieving user_id cookie:", err)

		// Redirect to login page if the user is not authenticated
		http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
		return
	}

	usernameCookie, err := r.Cookie("username")
	if err != nil {
		http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
		return
	}

	username, err := decodeCookie(usernameCookie.Value)
	if err != nil {
		http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
		return
	}

	// Retrieve the "averageScore" cookie
	averageScoreCookie, err := r.Cookie("averageScore")
	var averageScore float64
	if err != nil {
		averageScore = 0.0 // Default value when user has not taken any assessments
	} else {
		averageScore, err = strconv.ParseFloat(averageScoreCookie.Value, 64)
		if err != nil {
			log.Printf("Error parsing averageScore cookie: %v", err)
			averageScore = 0.0
		}
	}

	// Retrieve the "Message" cookie
	messageCookie, err := r.Cookie("message")
	var message string
	if err != nil {
		message = "" // Default to an empty message if not set
	} else {
		message = messageCookie.Value
	}

	// Debugging: Log the retrieved values
	log.Printf("Retrieved Average Score: %v", averageScore)
	log.Printf("Retrieved Low Score Message: %v", message)

	tmpl, err := template.ParseFiles("view/home.html")
	if err != nil {
		log.Printf("Template parsing error: %v\n", err)
		http.Error(w, "Internal server error.", http.StatusInternalServerError)
		return
	}

	tmpl.Execute(w, struct {
		Username     string
		AverageScore int // Convert float64 to int
		Message      string
	}{
		Username:     username,
		AverageScore: int(averageScore), // Convert to int
		Message:      message,
	})
}

// logoutHandler logs the user out by clearing the session and redirecting to the login page
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// Delete cookies by setting MaxAge to -1
	http.SetCookie(w, &http.Cookie{
		Name:   "username",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.SetCookie(w, &http.Cookie{
		Name:   "userID",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.SetCookie(w, &http.Cookie{
		Name:   "averageScore",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.SetCookie(w, &http.Cookie{
		Name:   "message",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	// Redirect to login page
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// Helper function to render error messages
func renderError(w http.ResponseWriter, message string) {
	tmpl, _ := template.ParseFiles("view/register.html")
	tmpl.Execute(w, struct {
		ErrorMessage string
	}{ErrorMessage: message})
}

// ProfileData struct to store user details for rendering in the template
type ProfileData struct {
	Username     string
	Email        string
	DateOfBirth  string
	ContactNo    string
	ErrorMessage string
	Message      string
}

// ProfileHandler handles GET and POST requests for the profile page
// ProfileHandler handles GET and POST requests for the profile page
func ProfileHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Retrieve username from cookie
	cookie, err := r.Cookie("username")
	if err != nil || cookie.Value == "" {
		log.Println("Error retrieving cookie or cookie is empty:", err)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Decode the cookie value (if it was encoded)
	username, err := decodeCookie(cookie.Value) // Ensure this function correctly decodes the cookie
	if err != nil {
		log.Println("Error decoding cookie:", err)
		http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
		return
	}

	userIDcookie, err := r.Cookie("userID")
	if err != nil || cookie.Value == "" {
		log.Println("Error retrieving user_id cookie:", err)

		// Redirect to login page if the user is not authenticated
		http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
		return
	}

	log.Println("Error retrieving cookie or cookie is empty:", userIDcookie)

	log.Println("Authenticated user:", username) // Debugging log

	if r.Method == http.MethodGet {
		// Fetch user details from the database
		user, err := model.GetUserByUsername(db, username)
		if err != nil {
			log.Printf("Error fetching user details: %v", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// Format DateOfBirth for HTML input field
		formattedDOB := user.DateOfBirth.Format("2006-01-02")

		// Render profile page
		tmpl, err := template.ParseFiles("view/profile.html")
		if err != nil {
			log.Printf("Template parsing error: %v", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		tmpl.Execute(w, ProfileData{
			Username:     user.Username,
			Email:        user.Email,
			DateOfBirth:  formattedDOB, // Correct format for <input type="date">
			ContactNo:    user.ContactNo,
			ErrorMessage: "",
			Message:      "",
		})
	} else if r.Method == http.MethodPost {
		// Get form values
		newUsername := r.FormValue("username")
		newEmail := r.FormValue("email")
		newPassword := r.FormValue("password")
		newContactNo := r.FormValue("contactNo")
		newDOB := r.FormValue("dob")

		// Get the current user details from the database
		user, err := model.GetUserByUsername(db, username)
		if err != nil {
			log.Printf("Error fetching user details: %v", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// Validate email
		if !isValidEmail(newEmail) {
			renderProfileError(w, newUsername, newEmail, newDOB, newContactNo, "Invalid email address.")
			return
		}
		// Validate contact number only if it has changed
		if newContactNo != user.ContactNo {
			// Validate contact number (must be exactly 8 digits and numeric)
			if !isValidContact(newContactNo) {
				renderProfileError(w, newUsername, newEmail, newDOB, newContactNo, "Contact number must be exactly 8 digits.")
				return
			}
			// Check if contact number is already registered (except for current user)
			contactExists, err := model.CheckIfContactExists(db, newContactNo)
			if err != nil {
				http.Error(w, "Database error", http.StatusInternalServerError)
				return
			}
			if contactExists {
				renderProfileError(w, newUsername, newEmail, newDOB, newContactNo, "Contact number is already registered.")
				return
			}
		}

		// Validate password if changed
		if newPassword != "" && !isValidPassword(newPassword) {
			renderProfileError(w, newUsername, newEmail, newDOB, newContactNo, "New password must be at least 8 characters long.")
			return
		}
		// Get the current hashed password from the database
		oldHashedPassword, err := model.GetCurrentHashedPasswordByName(db, username)
		if err != nil {
			log.Printf("Fetching password for user ID: %s", username)
			http.Error(w, "Failed to retrieve current password", http.StatusInternalServerError)
			return
		}
		hashedPassword := hashPassword(newPassword)
		// Compare old and new hashed passwords
		if hashedPassword == oldHashedPassword {
			renderProfileError(w, newUsername, newEmail, newDOB, newContactNo, "New password cannot be the same as the old password")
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
				renderProfileError(w, username, newEmail, newDOB, newContactNo, "Username already taken.")
				return
			}
		}

		// Parse Date of Birth
		parsedDOB, err := time.Parse("2006-01-02", newDOB)
		if err != nil {
			log.Println("Error parsing date of birth:", err)
			renderProfileError(w, newUsername, newEmail, newDOB, newContactNo, "Invalid date format.")
			return
		}
		// Update user in the database
		err = model.UpdateUser(db, username, newUsername, newEmail, newPassword, parsedDOB, newContactNo)
		if err != nil {
			log.Printf("Error updating user profile: %v", err)
			http.Error(w, "Failed to update profile. Please try again.", http.StatusInternalServerError)
			return
		}

		// Clear the cookie (force user to log in again)
		http.SetCookie(w, &http.Cookie{
			Name:    "username",
			Value:   "",
			Expires: time.Now().Add(-time.Hour),
			Path:    "/",
		})
		//if profile updated successfully, render the success page
		tmpl, err := template.ParseFiles("view/profileUpdateSuccess.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
	}
}

// render the profileUpdateSuccess page
func ProfileUpdateSuccessHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("view/profileUpdateSuccess.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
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
		// Render success page
		tmpl, err := template.ParseFiles("view/forgotPasswordSuccess.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	}
}

// render the forgotPasswordSuccess page
func ForgotPasswordSuccessHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("view/forgotPasswordSuccess.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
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

	cookie, err := r.Cookie("userID")
	if err != nil || cookie.Value == "" {
		log.Println("Error retrieving user_id cookie:", err)

		// Redirect to login page if the user is not authenticated
		http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
		return
	}

	// Log the valid user_id cookie
	log.Printf("Valid user_id cookie found: %s", cookie.Value)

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
	//if verification is successful, render the reset password page
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("view/resetPassword.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, struct {
			Token        string
			ErrorMessage string
		}{Token: token, ErrorMessage: ""})
		return
	}
	//if user updates password
	if r.Method == http.MethodPost {
		newPassword := r.FormValue("new-password")
		confirmPassword := r.FormValue("confirm-password")
		//validate new password with confirm password
		if newPassword != confirmPassword {
			renderResetPasswordError(w, token, "Passwords do not match")
			return
		}
		//validate password length
		if newPassword != "" && !isValidPassword(newPassword) {
			renderResetPasswordError(w, token, "Password must be at least 8 characters long")
			return
		}
		// Get the current hashed password from the database
		oldHashedPassword, err := model.GetCurrentHashedPassword(db, userID)
		if err != nil {
			log.Printf("Fetching password for user ID: %d", userID)
			http.Error(w, "Failed to retrieve current password", http.StatusInternalServerError)
			return
		}

		hashedPassword := hashPassword(newPassword)
		// Compare old and new hashed passwords
		if hashedPassword == oldHashedPassword {
			renderResetPasswordError(w, token, "New password cannot be the same as the old password")
			return
		}

		// Update password in database
		err = model.ResetPassword(db, userID, hashedPassword)
		if err != nil {
			http.Error(w, "Failed to reset password", http.StatusInternalServerError)
			return
		}

		// Render success page
		tmpl, err := template.ParseFiles("view/resetPasswordSuccess.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	}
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

// render the resetPasswordSuccess page handler
func ResetPasswordSuccessHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := template.ParseFiles("view/resetPasswordSuccess.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
		return
	}
}

// Helper function to render error messages within reset password page
func renderResetPasswordError(w http.ResponseWriter, token, message string) {
	tmpl, err := template.ParseFiles("view/resetPassword.html")
	if err != nil {
		log.Printf("Template parsing error: %v\n", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Pass both ErrorMessage and Token
	tmpl.Execute(w, struct {
		Token        string
		ErrorMessage string
	}{
		Token:        token,
		ErrorMessage: message,
	})
}

// Helper function to render error messages within profile page
func renderProfileError(w http.ResponseWriter, username, email, dob, contactNo, errorMessage string) {
	tmpl, _ := template.ParseFiles("view/profile.html")
	tmpl.Execute(w, ProfileData{
		Username:     username,
		Email:        email,
		DateOfBirth:  dob,
		ContactNo:    contactNo,
		ErrorMessage: errorMessage,
	})
}
