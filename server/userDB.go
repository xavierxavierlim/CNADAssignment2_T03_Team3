package model

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"
)

// InitDB initializes a database connection using provided credentials and database name.
func InitDB(user, password, host, dbName string) (*sql.DB, error) {
	// Create a Data Source Name for connecting to the MySQL
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s", user, password, host, dbName)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	return db, nil
}

// GetUserIDByToken retrieves a user ID based on the verification token.
func GetUserIDByToken(db *sql.DB, token string) (int, error) {
	var userID int
	err := db.QueryRow("SELECT id FROM User WHERE verification_token = ?", token).Scan(&userID)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

// MarkUserAsVerified updates the database to mark a user as verified.
func MarkUserAsVerified(db *sql.DB, userID int) error {
	_, err := db.Exec("UPDATE User SET is_verified = TRUE WHERE id = ?", userID)
	return err
}

// GetUserByEmail retrieves the user's ID and verification status based on the email.
func GetUserByEmail(db *sql.DB, email string) (int, bool, error) {
	var userID int
	var isVerified bool
	err := db.QueryRow("SELECT id, is_verified FROM User WHERE email = ?", email).Scan(&userID, &isVerified)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, false, errors.New("user not found")
		}
		return 0, false, err
	}
	return userID, isVerified, nil
}

// UpdateVerificationToken updates the verification token for a user.
func UpdateVerificationToken(db *sql.DB, userID int, newToken string) error {
	_, err := db.Exec("UPDATE User SET verification_token = ? WHERE id = ?", newToken, userID)
	return err
}

// CheckIfUserExists checks if a user with the given email exists and returns their ID and verification status
func CheckIfUserExists(db *sql.DB, email string) (int, bool, error) {
	var id int
	var isVerified bool

	err := db.QueryRow("SELECT id, is_verified FROM User WHERE email = ?", email).Scan(&id, &isVerified)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, false, nil // No user found
		}
		log.Printf("Database query error in CheckIfUserExists: %v\n", err) // Log the exact error
		return 0, false, err
	}
	return id, isVerified, nil
}

// RegisterUser inserts a new user into the database
func RegisterUser(db *sql.DB, username, dob, email, contact, hashedPassword, token string) error {
	_, err := db.Exec("INSERT INTO User (username, DateOfBirth, email, ContactNo, password_hash, verification_token) VALUES (?, ?, ?, ?, ?, ?)",
		username, dob, email, contact, hashedPassword, token)
	return err
}

// CheckIfUsernameExists checks if a username is already taken
func CheckIfUsernameExists(db *sql.DB, username string) (bool, error) {
	var existingUsername string
	err := db.QueryRow("SELECT username FROM User WHERE username = ?", username).Scan(&existingUsername)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil // Username does not exist
		}
		return false, err // Database error
	}
	return true, nil
}

// CheckIfEmailExists checks if an email is already registered
func CheckIfEmailExists(db *sql.DB, email string) (bool, error) {
	var existingEmail string
	err := db.QueryRow("SELECT email FROM User WHERE email = ?", email).Scan(&existingEmail)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil // Email does not exist
		}
		return false, err // Database error
	}
	return true, nil
}

// CheckIfContactExists checks if a contact number is already registered
func CheckIfContactExists(db *sql.DB, contact string) (bool, error) {
	var existingContact string
	err := db.QueryRow("SELECT ContactNo FROM User WHERE ContactNo = ?", contact).Scan(&existingContact)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil // Contact does not exist
		}
		return false, err // Database error
	}
	return true, nil
}

// GetUserByEmail retrieves user details by email
func LoginUserByEmail(db *sql.DB, email string) (int, string, string, bool, error) {
	var userID int
	var username, storedPasswordHash string
	var isVerified bool

	err := db.QueryRow("SELECT id, username, password_hash, is_verified FROM User WHERE email = ?", email).
		Scan(&userID, &username, &storedPasswordHash, &isVerified)

	if err != nil {
		if err == sql.ErrNoRows {
			return 0, "", "", false, nil // No user found
		}
		return 0, "", "", false, err // Database error
	}
	return userID, username, storedPasswordHash, isVerified, nil
}

// User represents a user model.
type User struct {
	Username    string
	Email       string
	DateOfBirth time.Time
	ContactNo   string
}

// GetUserByUsername fetches user details by username.
func GetUserByUsername(db *sql.DB, username string) (*User, error) {
	var user User
	var dateOfBirth []byte // Use []byte for DATE fields

	err := db.QueryRow(
		"SELECT username, email, DateOfBirth, ContactNo FROM User WHERE username = ?",
		username,
	).Scan(&user.Username, &user.Email, &dateOfBirth, &user.ContactNo)

	if err != nil {
		return nil, err
	}

	// Parse the DateOfBirth to time.Time with ISO 8601 format
	if len(dateOfBirth) > 0 {
		// This handles the "T00:00:00Z" portion
		parsedDate, err := time.Parse(time.RFC3339, string(dateOfBirth))
		if err != nil {
			return nil, fmt.Errorf("error parsing DateOfBirth: %v", err)
		}
		user.DateOfBirth = parsedDate
	}

	return &user, nil
}

// IsUsernameTaken checks if a username already exists in the database.
func IsUsernameTaken(db *sql.DB, newUsername string) (bool, error) {
	var existingId int
	err := db.QueryRow("SELECT id FROM User WHERE username = ?", newUsername).Scan(&existingId)

	if err == sql.ErrNoRows {
		return false, nil // Username is not taken
	} else if err != nil {
		return false, err // Database error
	}
	return true, nil // Username is taken
}

// UpdateUser updates the user's profile information.
func UpdateUser(db *sql.DB, oldUsername, newUsername, newEmail, newPasswordHash string, dob time.Time, contactNo string) error {
	query := "UPDATE User SET username = ?, email = ?, DateOfBirth = ?, ContactNo = ?"
	args := []interface{}{newUsername, newEmail, dob, contactNo}

	// If a new password is provided, include it in the query
	if newPasswordHash != "" {
		query += ", password_hash = ?"
		args = append(args, newPasswordHash)
	}

	// Add condition to update the current user
	query += " WHERE username = ?"
	args = append(args, oldUsername)

	_, err := db.Exec(query, args...)
	return err
}

// UpdateResetToken updates a user's reset token in the database.
func UpdateResetToken(db *sql.DB, userID int, token string) error {
	_, err := db.Exec("UPDATE User SET reset_token = ? WHERE id = ?", token, userID)
	return err
}

// GetUserIDByResetToken retrieves a user ID using a reset token.
func GetUserIDByResetToken(db *sql.DB, token string) (int, error) {
	var userID int
	err := db.QueryRow("SELECT id FROM User WHERE reset_token = ?", token).Scan(&userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil // No matching token found
		}
		return 0, err
	}
	return userID, nil
}

// ResetPassword updates a user's password and clears the reset token.
func ResetPassword(db *sql.DB, userID int, hashedPassword string) error {
	_, err := db.Exec("UPDATE User SET password_hash = ?, reset_token = NULL WHERE id = ?", hashedPassword, userID)
	return err
}

// get current hashed password by userID
func GetCurrentHashedPassword(db *sql.DB, userID int) (string, error) {
	var hashedPassword string
	query := "SELECT password_hash FROM User WHERE id = ?"

	err := db.QueryRow(query, userID).Scan(&hashedPassword)
	if err != nil {
		log.Printf("Error fetching hashed password for user %d: %v", userID, err)
		return "", err
	}

	return hashedPassword, nil
}

// get current hashed password by username
func GetCurrentHashedPasswordByName(db *sql.DB, username string) (string, error) {
	var hashedPassword string
	query := "SELECT password_hash FROM User WHERE username = ?"

	err := db.QueryRow(query, username).Scan(&hashedPassword)
	if err != nil {
		log.Printf("Error fetching hashed password for user %s: %v", username, err)
		return "", err
	}

	return hashedPassword, nil
}

// GetUserIDByEmail retrieves a user ID by email.
func GetUserIDByEmail(db *sql.DB, email string) (int, error) {
	var userID int
	err := db.QueryRow("SELECT id FROM User WHERE email = ?", email).Scan(&userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil // No user found
		}
		return 0, err
	}
	return userID, nil
}
