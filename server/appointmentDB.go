package model

import (
	"database/sql"
	"fmt"
	"time"

	///"myapp/config" // Assuming you have a config package that loads environment variables
	_ "github.com/go-sql-driver/mysql" // MySQL driver (or PostgreSQL driver if using)
)

// Appointment struct to represent the appointment details
type Appointment struct {
	AppointmentID      int       `json:"appointment_id"`
	UserID             int       `json:"user_id"`
	AppointmentDate    time.Time `json:"appointment_date"`
	Status             string    `json:"status"`
	Priority           string    `json:"priority"`
	AssessmentResultID *int      `json:"assessment_result_id"` // New field to link to AssessmentResult
}

// Timeslot struct represents a single time slot for appointments
type Timeslot struct {
	TimeslotID  int
	StartTime   time.Time
	EndTime     time.Time
	IsAvailable bool
}

// db is the global database connection pool
var db *sql.DB

// GetAvailableTimeslots retrieves all available timeslots and converts them to Singapore Time (SGT) before displaying
func GetAvailableTimeslots(db *sql.DB) ([]Timeslot, error) {
	// Query to fetch all available timeslots (assuming they are stored in UTC)
	query := "SELECT TimeslotID, StartTime, EndTime FROM Timeslot WHERE IsAvailable = TRUE"
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("Error fetching timeslots: %v", err)
	}
	defer rows.Close()

	var timeslots []Timeslot

	// Load the Singapore time zone
	location, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		return nil, fmt.Errorf("Error loading Singapore timezone: %v", err)
	}

	// Loop through rows and convert times to Singapore Time
	for rows.Next() {
		var timeslot Timeslot
		if err := rows.Scan(&timeslot.TimeslotID, &timeslot.StartTime, &timeslot.EndTime); err != nil {
			return nil, fmt.Errorf("Error scanning timeslot: %v", err)
		}

		// Convert StartTime and EndTime to Singapore Time (SGT)
		timeslot.StartTime = timeslot.StartTime.In(location)
		timeslot.EndTime = timeslot.EndTime.In(location)

		// Add the timeslot to the list
		timeslots = append(timeslots, timeslot)
	}

	return timeslots, nil
}

// CreateAppointment creates a new appointment
func CreateAppointment(db *sql.DB, appointment Appointment) error {
	query := "INSERT INTO Appointment (UserID, AppointmentDate, Status, Priority, AssessmentResultID) VALUES (?, ?, ?, ?, ?)"
	_, err := db.Exec(query, appointment.UserID, appointment.AppointmentDate, appointment.Status, appointment.Priority, appointment.AssessmentResultID)
	if err != nil {
		return fmt.Errorf("Error creating appointment: %v", err)
	}
	return nil
}

// GetAllAppointments retrieves all appointments
func GetAllAppointments() ([]Appointment, error) {
	query := "SELECT AppointmentID, UserID, AppointmentDate, Status, Priority, AssessmentResultID FROM Appointment"
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("Error querying appointments: %v", err)
	}
	defer rows.Close()

	var appointments []Appointment
	for rows.Next() {
		var appointment Appointment
		if err := rows.Scan(&appointment.AppointmentID, &appointment.UserID, &appointment.AppointmentDate, &appointment.Status, &appointment.Priority, &appointment.AssessmentResultID); err != nil {
			return nil, fmt.Errorf("Error scanning row: %v", err)
		}
		appointments = append(appointments, appointment)
	}
	return appointments, nil
}

// GetAppointmentsByUserID retrieves all appointments by a specific user ID
func GetAppointmentsByUserID(db *sql.DB, userID int) ([]Appointment, error) {
	query := "SELECT AppointmentID, UserID, AppointmentDate, Status, Priority, AssessmentResultID FROM Appointment WHERE UserID = ?"
	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("Error querying appointments for userID %d: %v", userID, err)
	}
	defer rows.Close()

	var appointments []Appointment
	for rows.Next() {
		var appointment Appointment
		// Use sql.NullInt64 to handle NULL for AssessmentResultID
		var assessmentResultID sql.NullInt64

		if err := rows.Scan(&appointment.AppointmentID, &appointment.UserID, &appointment.AppointmentDate, &appointment.Status, &appointment.Priority, &assessmentResultID); err != nil {
			return nil, fmt.Errorf("Error scanning row: %v", err)
		}

		// Convert sql.NullInt64 to *int if valid, otherwise nil
		if assessmentResultID.Valid {
			// Create a pointer to the int value
			result := int(assessmentResultID.Int64)
			appointment.AssessmentResultID = &result // Assign the pointer
		} else {
			appointment.AssessmentResultID = nil // Set to nil if NULL
		}

		appointments = append(appointments, appointment)
	}

	return appointments, nil
}

// UpdateAppointment updates an existing appointment
func UpdateAppointment(appointment Appointment) error {
	query := "UPDATE Appointment SET AppointmentDate = ?, Status = ?, Priority = ?, AssessmentResultID = ? WHERE AppointmentID = ?"
	_, err := db.Exec(query, appointment.AppointmentDate, appointment.Status, appointment.Priority, appointment.AssessmentResultID, appointment.AppointmentID)
	if err != nil {
		return fmt.Errorf("Error updating appointment with ID %d: %v", appointment.AppointmentID, err)
	}
	return nil
}

// DeleteAppointment deletes an appointment from the database
func DeleteAppointment(appointmentID int) error {
	query := "DELETE FROM Appointment WHERE AppointmentID = ?"
	_, err := db.Exec(query, appointmentID)
	if err != nil {
		return fmt.Errorf("Error deleting appointment with ID %d: %v", appointmentID, err)
	}
	return nil
}
