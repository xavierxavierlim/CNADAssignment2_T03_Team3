package model

import (
	"database/sql"
	"fmt"
	"log"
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
	TimeslotID         int       `json:"timeslot_id"`          // Foreign Key to Timeslot
	ClinicID           int       `json:"clinic_id"`            // Foreign Key to Clinic
	ClinicName         string    `json:"clinic_name"`          // The name of the clinic
}

// Timeslot struct represents a single time slot for appointments
type Timeslot struct {
	TimeslotID  int       `json:"timeslot_id"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	IsAvailable bool      `json:"is_available"`
	ClinicID    int       `json:"clinic_id"`   // The ClinicID associated with the timeslot
	ClinicName  string    `json:"clinic_name"` // The name of the clinic
}

// db is the global database connection pool
var db *sql.DB

// GetAvailableTimeslots retrieves all available timeslots and converts them to Singapore Time (SGT) before displaying
func GetAvailableTimeslots(db *sql.DB) ([]Timeslot, error) {
	// Query to fetch all available timeslots along with the Clinic name and ClinicID
	query := `
    SELECT t.TimeslotID, t.StartTime, t.EndTime, t.ClinicID, c.name AS ClinicName
    FROM Timeslot t
    JOIN Clinic c ON t.ClinicID = c.id
    WHERE t.IsAvailable = TRUE`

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

	// Loop through rows and convert times to Singapore Time (SGT)
	for rows.Next() {
		var timeslot Timeslot
		if err := rows.Scan(&timeslot.TimeslotID, &timeslot.StartTime, &timeslot.EndTime, &timeslot.ClinicID, &timeslot.ClinicName); err != nil {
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

// GetTimeslotsByClinicID fetches all available timeslots for a specific clinic from the database
func GetTimeslotsByClinicID(db *sql.DB, clinicID int) ([]Timeslot, error) {
	var timeslots []Timeslot

	// Updated SQL query to filter by IsAvailable = TRUE
	query := `
    SELECT t.TimeslotID, t.StartTime, t.EndTime, t.ClinicID, c.name AS ClinicName
    FROM Timeslot t
    JOIN Clinic c ON t.ClinicID = c.id
    WHERE t.ClinicID = ? AND t.IsAvailable = TRUE
    ORDER BY t.StartTime ASC` // Order by StartTime in ascending order

	// Execute the query to fetch timeslots for the specified clinic
	rows, err := db.Query(query, clinicID)
	if err != nil {
		return nil, fmt.Errorf("Error fetching timeslots for clinic %d: %v", clinicID, err)
	}
	defer rows.Close()

	// Load the Singapore time zone
	location, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		return nil, fmt.Errorf("Error loading Singapore timezone: %v", err)
	}

	// Loop through the rows and populate the timeslots slice
	for rows.Next() {
		var timeslot Timeslot
		if err := rows.Scan(&timeslot.TimeslotID, &timeslot.StartTime, &timeslot.EndTime, &timeslot.ClinicID, &timeslot.ClinicName); err != nil {
			return nil, fmt.Errorf("Error scanning timeslot: %v", err)
		}

		// Convert StartTime and EndTime to Singapore Time (SGT)
		timeslot.StartTime = timeslot.StartTime.In(location)
		timeslot.EndTime = timeslot.EndTime.In(location)

		// Append the timeslot to the slice
		timeslots = append(timeslots, timeslot)
	}

	// Check for errors encountered during the iteration
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Error iterating through rows: %v", err)
	}

	return timeslots, nil
}

// GetTimeslotDetails fetches the details of the selected timeslot from the database
func GetTimeslotDetails(db *sql.DB, timeslotID int) (Timeslot, error) {
	var timeslot Timeslot
	query := `
    SELECT t.TimeslotID, t.StartTime, t.EndTime, t.ClinicID, c.name AS ClinicName
    FROM Timeslot t
    JOIN Clinic c ON t.ClinicID = c.id
    WHERE t.TimeslotID = ?`

	// Execute the query to fetch timeslot details
	err := db.QueryRow(query, timeslotID).Scan(&timeslot.TimeslotID, &timeslot.StartTime, &timeslot.EndTime, &timeslot.ClinicID, &timeslot.ClinicName)
	if err != nil {
		return timeslot, fmt.Errorf("Error fetching timeslot details: %v", err)
	}

	// Load the Singapore time zone
	location, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		return timeslot, fmt.Errorf("Error loading Singapore timezone: %v", err)
	}

	// Convert StartTime and EndTime to Singapore Time (SGT)
	timeslot.StartTime = timeslot.StartTime.In(location)
	timeslot.EndTime = timeslot.EndTime.In(location)

	return timeslot, nil
}

// CreateAppointment creates a new appointment and updates the availability of the corresponding timeslot
func CreateAppointment(db *sql.DB, appointment Appointment, timeslotID int) error {
	// Insert the new appointment into the database
	query := "INSERT INTO Appointment (UserID, AppointmentDate, Status, Priority, AssessmentResultID, TimeslotID, ClinicID) VALUES (?, ?, ?, ?, ?, ?, ?)"
	_, err := db.Exec(query, appointment.UserID, appointment.AppointmentDate, appointment.Status, appointment.Priority, appointment.AssessmentResultID, timeslotID, appointment.ClinicID)
	if err != nil {
		return fmt.Errorf("Error creating appointment: %v", err)
	}

	// Update the timeslot to set IsAvailable = false
	err = UpdateTimeslotAvailability(db, timeslotID)
	if err != nil {
		return fmt.Errorf("Error updating timeslot availability: %v", err)
	}

	return nil
}

// UpdateTimeslotAvailability updates the IsAvailable status of a timeslot
func UpdateTimeslotAvailability(db *sql.DB, timeslotID int) error {
	// Query to update the availability of the timeslot
	query := "UPDATE Timeslot SET IsAvailable = false WHERE TimeslotID = ?"
	_, err := db.Exec(query, timeslotID)
	if err != nil {
		return fmt.Errorf("Error updating timeslot availability: %v", err)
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
	// Updated query to join with the Clinic table to get the clinic name
	query := `
        SELECT a.AppointmentID, a.UserID, a.AppointmentDate, a.Status, a.Priority, a.AssessmentResultID, a.TimeslotID, a.ClinicID, c.name AS ClinicName
        FROM Appointment a
        JOIN Clinic c ON a.ClinicID = c.id
        WHERE a.UserID = ?
    `

	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("Error querying appointments for userID %d: %v", userID, err)
	}
	defer rows.Close()

	var appointments []Appointment
	// Load the Singapore time zone
	location, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		return nil, fmt.Errorf("Error loading Singapore timezone: %v", err)
	}

	for rows.Next() {
		var appointment Appointment
		// Use sql.NullInt64 to handle NULL for AssessmentResultID
		var assessmentResultID sql.NullInt64

		if err := rows.Scan(&appointment.AppointmentID, &appointment.UserID, &appointment.AppointmentDate, &appointment.Status, &appointment.Priority, &assessmentResultID, &appointment.TimeslotID, &appointment.ClinicID, &appointment.ClinicName); err != nil {
			return nil, fmt.Errorf("Error scanning row: %v", err)
		}

		// Convert the AppointmentDate to Singapore Time (SGT)
		appointment.AppointmentDate = appointment.AppointmentDate.In(location)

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

// GetAppointmentByID retrieves an appointment by its ID
func GetAppointmentByID(db *sql.DB, appointmentID int) (Appointment, error) {
	var appointment Appointment

	// Updated SQL query to get appointment details by ID, with Clinic name from the Clinic table
	query := `
        SELECT a.AppointmentID, a.UserID, a.AppointmentDate, a.Status, a.Priority, a.AssessmentResultID, a.TimeslotID, a.ClinicID, c.name AS ClinicName
        FROM Appointment a
        JOIN Clinic c ON a.ClinicID = c.id
        WHERE a.AppointmentID = ?` // Retrieve by AppointmentID

	// Execute the query and scan the result into the appointment struct
	row := db.QueryRow(query, appointmentID)

	// Handle any error from the database query
	err := row.Scan(
		&appointment.AppointmentID,
		&appointment.UserID,
		&appointment.AppointmentDate,
		&appointment.Status,
		&appointment.Priority,
		&appointment.AssessmentResultID,
		&appointment.TimeslotID,
		&appointment.ClinicID,
		&appointment.ClinicName,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return appointment, fmt.Errorf("appointment not found with ID %d", appointmentID)
		}
		return appointment, fmt.Errorf("error retrieving appointment: %v", err)
	}

	// Load the Singapore time zone
	location, err := time.LoadLocation("Asia/Singapore")
	if err != nil {
		return appointment, fmt.Errorf("Error loading Singapore timezone: %v", err)
	}

	// Convert the AppointmentDate to Singapore Time (SGT)
	appointment.AppointmentDate = appointment.AppointmentDate.In(location)

	return appointment, nil
}

// UpdateAppointment updates an appointment in the database
func UpdateAppointment(db *sql.DB, appointmentID string, newAppointmentDate time.Time) error {
	// Subtract 8 hours from the new appointment date to convert it to UTC (SGT -> UTC)
	newAppointmentDateUTC := newAppointmentDate.Add(-8 * time.Hour)

	// Log the UTC time being sent to the database
	log.Printf("Updated Appointment Date (UTC): %s", newAppointmentDateUTC)

	// SQL query to update the appointment date and time
	query := `UPDATE Appointment SET AppointmentDate = ? WHERE AppointmentID = ?`

	// Log the SQL query for debugging purposes
	log.Printf("Executing query: %s", query)
	log.Printf("Query parameters: newAppointmentDate = %s, appointmentID = %s", newAppointmentDateUTC, appointmentID)

	// Execute the query
	_, err := db.Exec(query, newAppointmentDateUTC, appointmentID)
	if err != nil {
		log.Printf("Error updating appointment: %v", err)
		return fmt.Errorf("Error updating appointment: %v", err)
	}

	// Log confirmation if the appointment was updated successfully
	log.Printf("Appointment %s updated successfully with new date: %s", appointmentID, newAppointmentDateUTC)

	return nil
}

// DeleteAppointment deletes an appointment from the database
func DeleteAppointment(db *sql.DB, appointmentID int) error {
	// Prepare the query to delete the appointment
	query := "DELETE FROM Appointment WHERE AppointmentID = ?"
	_, err := db.Exec(query, appointmentID)
	return err
}
