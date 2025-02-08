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
	// Log session info and request details
	log.Printf("Request Method: %s", r.Method)
	log.Printf("Request URL: %s", r.URL)
	log.Printf("User-Agent: %s", r.UserAgent())

	// Log all cookies for session tracking
	cookies := r.Cookies()
	for _, cookie := range cookies {
		log.Printf("Cookie: %s = %s", cookie.Name, cookie.Value)
	}

	// Fetch available timeslots from the model
	timeslots, err := model.GetAvailableTimeslots(db)
	if err != nil {
		log.Printf("Error retrieving available timeslots: %v", err)
		http.Error(w, "Error retrieving available timeslots", http.StatusInternalServerError)
		return
	}

	// Log number of timeslots retrieved
	log.Printf("Retrieved %d available timeslots", len(timeslots))

	// If the user selects a timeslot, store it in a cookie
	if r.Method == http.MethodPost {
		// Log the form submission details
		log.Println("Form submitted, processing POST request.")

		// Retrieve the selected timeslot ID from the form
		timeslotID := r.FormValue("timeslot")
		log.Printf("Received timeslot ID from form: %s", timeslotID)

		// Check if the timeslot ID is empty (in case no timeslot was selected)
		if timeslotID == "" {
			http.Error(w, "No timeslot selected", http.StatusBadRequest)
			log.Printf("Error: No timeslot selected.")
			return
		}

		// Log that the timeslot ID was selected successfully
		log.Printf("User selected timeslot ID: %s", timeslotID)

		// Create a cookie to store the selected timeslot ID
		cookie := &http.Cookie{
			Name:     "selected_timeslot", // Name of the cookie
			Value:    timeslotID,          // Value (selected timeslot ID)
			Path:     "/",                 // Available for the entire site
			HttpOnly: false,               // Temporarily make it accessible for debugging
		}

		// Set the cookie in the response
		http.SetCookie(w, cookie)

		// Log the cookie set in the response
		log.Printf("Cookie set: selected_timeslot = %s", timeslotID)

		// Redirect to the confirmation page or another page
		log.Println("Redirecting to /confirm-appointment.")
		http.Redirect(w, r, "/confirm-appointment", http.StatusSeeOther)
		return
	}

	// Log the rendering of the available timeslots template
	log.Println("Rendering available timeslots page.")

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

	log.Println("Timeslots rendered successfully to the view.")
}

// ConfirmAppointment handles confirming the appointment after the user has selected a timeslot
func ConfirmAppointment(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Retrieve the cookie containing the selected timeslot
	cookie, err := r.Cookie("selected_timeslot")
	if err != nil {
		http.Error(w, "No timeslot selected", http.StatusBadRequest)
		return
	}

	// Retrieve the timeslot ID from the cookie
	timeslotID := cookie.Value

	// Fetch the timeslot details from the database using the timeslot ID
	var timeslot model.Timeslot
	err = db.QueryRow("SELECT TimeslotID, StartTime, EndTime FROM Timeslot WHERE TimeslotID = ?", timeslotID).Scan(&timeslot.TimeslotID, &timeslot.StartTime, &timeslot.EndTime)
	if err != nil {
		http.Error(w, "Error fetching timeslot details", http.StatusInternalServerError)
		return
	}

	// Parse the confirmation template
	tmpl, err := template.ParseFiles("view/confirmAppointment.html")
	if err != nil {
		http.Error(w, "Internal server error 1", http.StatusInternalServerError)
		return
	}

	// Handle POST request when the user confirms the appointment
	if r.Method == http.MethodPost && r.FormValue("confirm") == "true" {
		// Create the new appointment
		var newAppointment model.Appointment
		newAppointment.UserID = 1                           // Example User ID, replace with session or logged-in user's ID
		newAppointment.AppointmentDate = timeslot.StartTime // Use StartTime for appointment date (as time.Time)
		newAppointment.Status = "Scheduled"                 // Set status as scheduled
		newAppointment.Priority = "Low"                     // Default priority
		// Set the AssessmentResultID to nil (or use a valid ID if there's an assessment)
		var assessmentResultID *int
		newAppointment.AssessmentResultID = assessmentResultID // nil if no assessment result is linked

		// Insert the new appointment into the database
		err = model.CreateAppointment(db, newAppointment)
		if err != nil {
			tmpl.Execute(w, map[string]interface{}{"Error": "Failed to create appointment"})
			return
		}

		// Appointment created successfully, clear the cookie
		http.SetCookie(w, &http.Cookie{
			Name:   "selected_timeslot",
			Value:  "",
			Path:   "/",
			MaxAge: -1, // Expire the cookie
		})

		// Show success message and confirm the appointment
		tmpl.Execute(w, map[string]interface{}{
			"Success":  "Appointment created successfully",
			"Timeslot": timeslot,
		})
		return
	}

	// Display the timeslot details to confirm before creating the appointment
	tmpl.Execute(w, map[string]interface{}{
		"Timeslot": timeslot,
	})
}

// ViewAppointments handles displaying all appointments for a user
func ViewAppointments(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	tmpl, err := template.ParseFiles("view/viewAppointment.html")
	if err != nil {
		log.Printf("Error parsing template: %v", err)
		http.Error(w, "Internal Server Error | View Appointments", http.StatusInternalServerError)
		return
	}

	// Retrieve user_id cookie
	cookie, err := r.Cookie("userID")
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
