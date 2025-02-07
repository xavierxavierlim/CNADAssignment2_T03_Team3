package controller

import (
	model "CNADAssignment2_T03_Team3/server"
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

// AvailableTimeslots handles the page to display available timeslots for appointment
func AvailableTimeslots(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Fetch available timeslots from the model
	timeslots, err := model.GetAvailableTimeslots(db)
	if err != nil {
		log.Printf("Error retrieving available timeslots: %v", err)
		http.Error(w, "Error retrieving available timeslots", http.StatusInternalServerError)
		return
	}

	// Parse and render the timeslots template
	tmpl, err := template.ParseFiles("view/availableTimeslots.html")
	if err != nil {
		log.Printf("Error parsing template: %v", err)
		http.Error(w, "Error rendering available timeslots", http.StatusInternalServerError)
		return
	}

	// Pass the timeslots data to the view
	tmpl.Execute(w, map[string]interface{}{
		"Timeslots": timeslots,
	})
}

/*
// CreateAppointment handles creating a new appointment
func CreateAppointment(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	tmpl, err := template.ParseFiles("view/create_appointment.html")
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Handle POST request to create a new appointment
	if r.Method == http.MethodPost {
		var newAppointment model.Appointment
		newAppointment.UserID, err = strconv.Atoi(r.FormValue("user_id"))
		if err != nil {
			tmpl.Execute(w, map[string]interface{}{"Error": "Invalid user ID"})
			return
		}

		newAppointment.AppointmentDate = r.FormValue("appointment_date")
		newAppointment.Status = r.FormValue("status")
		newAppointment.Priority = r.FormValue("priority")
		newAppointment.AssessmentResultID, err = strconv.Atoi(r.FormValue("assessment_result_id"))
		if err != nil {
			newAppointment.AssessmentResultID = 0 // No assessment linked
		}

		// Validate input
		if newAppointment.UserID == 0 || newAppointment.AppointmentDate == "" {
			tmpl.Execute(w, map[string]interface{}{"Error": "User ID and appointment date are required"})
			return
		}

		// Call model to create the appointment in the database
		err = model.CreateAppointment(db, newAppointment)
		if err != nil {
			tmpl.Execute(w, map[string]interface{}{"Error": "Failed to create appointment"})
			return
		}

		// Render success message
		tmpl.Execute(w, map[string]interface{}{"Success": "Appointment created successfully"})
		return
	}

	// Display the form for creating an appointment
	tmpl.Execute(w, nil)
}
*/
// ViewAppointments handles displaying all appointments for a user
func ViewAppointments(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	tmpl, err := template.ParseFiles("view/viewAppointment.html")
	if err != nil {
		log.Printf("Error parsing template: %v", err)
		http.Error(w, "Internal Server Error | View Appointments", http.StatusInternalServerError)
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
		log.Printf("Failed to convert user_id to int: %v", err)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Log the user ID for debugging
	log.Printf("Retrieved userID: %d", userID)

	// Retrieve appointments for the user
	appointments, err := model.GetAppointmentsByUserID(db, userID)
	if err != nil {
		log.Printf("Error retrieving appointments: %v", err)
		http.Error(w, "Failed to retrieve appointments", http.StatusInternalServerError)
		return
	}

	// Log the number of appointments retrieved
	log.Printf("Retrieved %d appointments for userID: %d", len(appointments), userID)

	// If no appointments found, log and return a message
	if len(appointments) == 0 {
		log.Printf("No appointments found for userID: %d", userID)
	}

	// Pass appointments data to the view
	err = tmpl.Execute(w, map[string]interface{}{
		"Appointments": appointments,
		"UserID":       userID,
	})
	if err != nil {
		log.Printf("Error executing template: %v", err)
		http.Error(w, "Failed to render appointments", http.StatusInternalServerError)
	}
}

// UpdateAppointment handles updating an existing appointment
/*
func UpdateAppointment(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	tmpl, err := template.ParseFiles("view/update_appointment.html")
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Extract the appointment ID from the URL parameters
	appointmentID, err := strconv.Atoi(r.URL.Query().Get("appointment_id"))
	if err != nil {
		http.Error(w, "Invalid appointment ID", http.StatusBadRequest)
		return
	}

	// Retrieve appointment details from the database
	appointment, err := model.GetAppointmentByID(db, appointmentID)
	if err != nil {
		http.Error(w, "Failed to retrieve appointment", http.StatusInternalServerError)
		return
	}

	if r.Method == http.MethodPost {
		// Update the appointment with new data from the form
		appointment.AppointmentDate = r.FormValue("appointment_date")
		appointment.Status = r.FormValue("status")
		appointment.Priority = r.FormValue("priority")
		appointment.AssessmentResultID, err = strconv.Atoi(r.FormValue("assessment_result_id"))
		if err != nil {
			appointment.AssessmentResultID = 0 // No assessment linked
		}

		// Validate input
		if appointment.AppointmentDate == "" {
			tmpl.Execute(w, map[string]interface{}{"Error": "Appointment date is required"})
			return
		}

		// Call the model to update the appointment in the database
		err = model.UpdateAppointment(db, *appointment)
		if err != nil {
			tmpl.Execute(w, map[string]interface{}{"Error": "Failed to update appointment"})
			return
		}

		// Render success message
		tmpl.Execute(w, map[string]interface{}{"Success": "Appointment updated successfully"})
		return
	}

	// Display the form with current appointment data
	tmpl.Execute(w, map[string]interface{}{
		"Appointment": appointment,
	})
}

// DeleteAppointment handles deleting an appointment
func DeleteAppointment(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Extract the appointment ID from the URL parameters
	appointmentID, err := strconv.Atoi(r.URL.Query().Get("appointment_id"))
	if err != nil {
		http.Error(w, "Invalid appointment ID", http.StatusBadRequest)
		return
	}

	// Call the model to delete the appointment
	err = model.DeleteAppointment(db, appointmentID)
	if err != nil {
		http.Error(w, "Failed to delete appointment", http.StatusInternalServerError)
		return
	}

	// Redirect to the appointments page after deletion
	http.Redirect(w, r, "/appointments", http.StatusSeeOther)
}
*/
