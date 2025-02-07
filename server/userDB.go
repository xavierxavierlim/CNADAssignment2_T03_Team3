package model

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// User struct represents a user in the system with their details
type User struct {
	ID                int
	Username          string
	DateOfBirth       string
	Email             string
	ContactNo         string
	PasswordHash      string
	VerificationToken string
	IsVerified        bool
}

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

// GetUserByID retrieves a user's details from the database using their unique ID.
func GetUserByID(db *sql.DB, userID int) (User, error) {
	var user User
	err := db.QueryRow(`
        SELECT id, username, DateOfBirth, email, ContactNo, is_verified 
        FROM User WHERE id = ?`, userID).
		Scan(&user.ID, &user.Username, &user.DateOfBirth, &user.Email, &user.ContactNo, &user.IsVerified)
	if err != nil {
		if err == sql.ErrNoRows {
			return user, errors.New("user not found")
		}
		return user, err
	}
	return user, nil
}

// GetUserByEmailOrPhone retrieves a user by their email or phone number
func GetUserByEmailOrPhone(db *sql.DB, email, phone string) (User, string, error) {
	var user User
	var passwordHash string

	// SQL query to fetch user by email or phone
	query := `
        SELECT id, username, DateOfBirth, email, ContactNo, password_hash, is_verified 
        FROM User WHERE email = ? OR ContactNo = ?`
	err := db.QueryRow(query, email, phone).
		Scan(&user.ID, &user.Username, &user.DateOfBirth, &user.Email, &user.ContactNo, &passwordHash, &user.IsVerified)
	if err != nil {
		if err == sql.ErrNoRows {
			return user, "", errors.New("user not found")
		}
		return user, "", err
	}
	return user, passwordHash, nil
}

// CreateUser inserts a new user record into the database, including their hashed password and verification token.
func CreateUser(db *sql.DB, newUser User) error {
	// Debug: Log the input user details (excluding password for security)
	log.Printf("Creating user: Username=%s, Email=%s, ContactNo=%s, DOB=%s, Verified=%t",
		newUser.Username, newUser.Email, newUser.ContactNo, newUser.DateOfBirth, newUser.IsVerified)

	// Hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newUser.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("Error hashing password: %v", err)
		return err
	}

	// Insert the user record into the database
	result, err := db.Exec(`
        INSERT INTO User (username, DateOfBirth, email, ContactNo, password_hash, verification_token, is_verified) 
        VALUES (?, ?, ?, ?, ?, ?, ?)`,
		newUser.Username, newUser.DateOfBirth, newUser.Email, newUser.ContactNo,
		string(hashedPassword), newUser.VerificationToken, newUser.IsVerified,
	)
	if err != nil {
		log.Printf("Error inserting user into database: %v", err)
		return err
	}

	// Log the result of the insertion for debugging
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error fetching rows affected: %v", err)
		return err
	}
	log.Printf("User created successfully: Email=%s, RowsAffected=%d", newUser.Email, rowsAffected)

	return nil
}

// UpdateUserProfile updates the user's profile and optionally their password in the database.
func UpdateUserProfile(db *sql.DB, userID int, updatedUser User, password string) error {
	if password != "" {
		// Hash the new password if provided
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		_, err = db.Exec(`
            UPDATE User SET username = ?, email = ?, ContactNo = ?, password_hash = ? 
            WHERE id = ?`,
			updatedUser.Username, updatedUser.Email, updatedUser.ContactNo, string(hashedPassword), userID,
		)
		return err
	}

	// Update user profile without password
	_, err := db.Exec(`
        UPDATE User SET username = ?, email = ?, ContactNo = ? 
        WHERE id = ?`,
		updatedUser.Username, updatedUser.Email, updatedUser.ContactNo, userID,
	)
	return err
}

// GetAllUsers retrieves all users (optional for admin or debugging purposes)
func GetAllUsers(db *sql.DB) ([]User, error) {
	var users []User

	// SQL query to fetch all users
	rows, err := db.Query(`
        SELECT id, username, DateOfBirth, email, ContactNo, is_verified 
        FROM User`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Username, &user.DateOfBirth, &user.Email, &user.ContactNo, &user.IsVerified)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

// DeleteUser deletes a user record from the database based on their ID.
func DeleteUser(db *sql.DB, userID string) error {
	_, err := db.Exec("DELETE FROM users WHERE id = ?", userID)
	return err
}

// VerifyUserByToken verifies a user's email using the provided token and updates their registration status.
func VerifyUserByToken(db *sql.DB, token string) error {
	log.Printf("Verifying user with token: %s", token)

	// Update the user's registration status based on the token
	result, err := db.Exec(`
        UPDATE users 
        SET is_verified = 'Verified', verification_token = NULL 
        WHERE verification_token = ?`, token)
	if err != nil {
		log.Printf("Database error while verifying token: %v", err)
		return err
	}

	// Check how many rows were updated
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error retrieving rows affected: %v", err)
		return err
	}

	log.Printf("Rows affected during verification: %d", rowsAffected)
	if rowsAffected == 0 {
		log.Println("No rows were updated. Token may be invalid or already used.")
		return sql.ErrNoRows
	}

	log.Println("User verification successful")
	return nil
}
