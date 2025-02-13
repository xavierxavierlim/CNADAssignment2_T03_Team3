package controller

import (
	model "CNADAssignment2_T03_Team3/server"
	"database/sql"
	"encoding/base64"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"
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

	// Retrieve the user_id cookie to verify that the user is logged in
	cookie, err := r.Cookie("userID")
	if err != nil || cookie.Value == "" {
		log.Println("Error retrieving user_id cookie:", err)

		// Redirect to login page if the user is not authenticated
		http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
		return
	}

	// Log the valid user_id cookie
	log.Printf("Valid user_id cookie found: %s", cookie.Value)

	// Retrieve the selected_clinic cookie
	clinicCookie, err := r.Cookie("selected_clinic")
	if err != nil || clinicCookie.Value == "" {
		log.Println("Error retrieving selected_clinic cookie:", err)
		http.Error(w, "No clinic selected", http.StatusBadRequest)
		return
	}

	// Convert the clinicID from the cookie value (string) to an integer
	clinicID, err := strconv.Atoi(clinicCookie.Value)
	if err != nil {
		log.Printf("Error converting selected_clinic cookie to int: %v", err)
		http.Error(w, "Invalid clinic ID", http.StatusBadRequest)
		return
	}

	log.Printf("Retrieved selected clinic ID: %d", clinicID)

	// Fetch available timeslots from the model
	timeslots, err := model.GetTimeslotsByClinicID(db, clinicID)
	if err != nil {
		log.Printf("Error retrieving available timeslots: %v", err)
		http.Error(w, "Error retrieving available timeslots", http.StatusInternalServerError)
		return
	}

	// Fetch clinic details based on the clinicID
	clinicDetails, err := model.GetClinicByID(db, clinicID)
	if err != nil {
		log.Printf("Error retrieving clinic details for clinic %d: %v", clinicID, err)
		http.Error(w, "Error retrieving clinic details", http.StatusInternalServerError)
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
		"Clinic":    clinicDetails,
	})

	log.Println("Timeslots rendered successfully to the view.")
}

// AvailableTimeslots handles the page to display available timeslots for appointment
func AvailableTimeslotsByID(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Log session info and request details
	log.Printf("Request Method: %s", r.Method)
	log.Printf("Request URL: %s", r.URL)
	log.Printf("User-Agent: %s", r.UserAgent())

	// Log all cookies for session tracking
	cookies := r.Cookies()
	for _, cookie := range cookies {
		log.Printf("Cookie: %s = %s", cookie.Name, cookie.Value)
	}

	// Retrieve the user_id cookie to verify that the user is logged in
	cookie, err := r.Cookie("userID")
	if err != nil || cookie.Value == "" {
		log.Println("Error retrieving user_id cookie:", err)

		// Redirect to login page if the user is not authenticated
		http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
		return
	}

	// Log the valid user_id cookie
	log.Printf("Valid user_id cookie found: %s", cookie.Value)

	// Retrieve the selected_clinic cookie
	clinicCookie, err := r.Cookie("selected_clinic")
	if err != nil || clinicCookie.Value == "" {
		log.Println("Error retrieving selected_clinic cookie:", err)
		http.Error(w, "No clinic selected", http.StatusBadRequest)
		return
	}

	// Convert the clinicID from the cookie value (string) to an integer
	clinicID, err := strconv.Atoi(clinicCookie.Value)
	if err != nil {
		log.Printf("Error converting selected_clinic cookie to int: %v", err)
		http.Error(w, "Invalid clinic ID", http.StatusBadRequest)
		return
	}

	log.Printf("Retrieved selected clinic ID: %d", clinicID)

	// Fetch available timeslots from the model
	timeslots, err := model.GetTimeslotsByClinicID(db, clinicID)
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

func ConfirmAppointment(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Retrieve the user_id cookie to verify that the user is logged in
	cookie, err := r.Cookie("userID")
	if err != nil || cookie.Value == "" {
		log.Println("Error retrieving userID cookie:", err)

		// Redirect to login page if the user is not authenticated
		log.Println("User is not authenticated, redirecting to login page.")
		http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
		return
	}

	// Decode the base64 encoded userID
	decodedUserID, err := base64.StdEncoding.DecodeString(cookie.Value)
	if err != nil {
		log.Printf("Error decoding userID from base64: %v", err)
		http.Error(w, "Failed to decode user ID", http.StatusInternalServerError)
		return
	}

	// Log the decoded value (it should be a string now)
	log.Printf("Decoded userID: %s", string(decodedUserID))

	// Convert the decoded userID (which is expected to be an integer string) to an integer
	userID, err := strconv.Atoi(string(decodedUserID))
	if err != nil {
		log.Printf("Error converting decoded userID to integer: %v", err)
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Retrieve the cookie containing the selected timeslot
	timeslotCookie, err := r.Cookie("selected_timeslot")
	if err != nil {
		log.Println("Error retrieving timeslot cookie:", err)
		http.Error(w, "No timeslot selected", http.StatusBadRequest)
		return
	}

	// Convert the timeslotID (which is stored as a string) to an integer
	timeslotInt, err := strconv.Atoi(timeslotCookie.Value)
	if err != nil {
		log.Printf("Error converting timeslotID to integer: %v", err)
		http.Error(w, "Invalid timeslot ID", http.StatusBadRequest)
		return
	}

	// Log the timeslot ID conversion success
	log.Printf("Timeslot ID converted successfully: %d", timeslotInt)

	// Fetch the timeslot details from the model
	log.Println("Fetching timeslot details from the database.")
	timeslot, err := model.GetTimeslotDetails(db, timeslotInt)
	if err != nil {
		log.Printf("Error fetching timeslot details: %v", err) // Log the error for debugging
		http.Error(w, "Error fetching timeslot details", http.StatusInternalServerError)
		return
	}

	// Log the fetched timeslot data
	log.Printf("Fetched timeslot details: %+v", timeslot)

	// Parse the confirmation template
	log.Println("Parsing confirmation template.")
	tmpl, err := template.ParseFiles("view/confirmAppointment.html")
	if err != nil {
		log.Printf("Error parsing template: %v", err) // Log the error for debugging
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Handle POST request when the user confirms the appointment
	if r.Method == http.MethodPost && r.FormValue("confirm") == "true" {
		log.Println("Confirm appointment POST request received.")

		// Create the new appointment
		var newAppointment model.Appointment
		newAppointment.UserID = userID                      // Example User ID, replace with session or logged-in user's ID
		newAppointment.AppointmentDate = timeslot.StartTime // Use StartTime for appointment date (as time.Time)
		newAppointment.Status = "Scheduled"                 // Set status as scheduled
		newAppointment.Priority = "Moderate"                // Default priority
		var assessmentResultID *int
		newAppointment.AssessmentResultID = assessmentResultID // nil if no assessment result is linked
		newAppointment.ClinicID = timeslot.ClinicID            // Assign the clinic ID from timeslot

		// Log the new appointment creation
		log.Printf("Creating appointment: %+v", newAppointment)

		// Insert the new appointment into the database through model
		err = model.CreateAppointment(db, newAppointment, timeslotInt)
		if err != nil {
			log.Printf("Error creating appointment: %v", err) // Log the error for debugging
			tmpl.Execute(w, map[string]interface{}{"Error": "Failed to create appointment"})
			return
		}

		// Appointment created successfully, clear the cookie
		log.Println("Appointment created successfully, clearing timeslot cookie.")
		http.SetCookie(w, &http.Cookie{
			Name:   "selected_timeslot",
			Value:  "",
			Path:   "/",
			MaxAge: -1, // Expire the cookie
		})

		// Show success message and confirm the appointment
		log.Println("Rendering confirmation page.")
		tmpl.Execute(w, map[string]interface{}{
			"Success":  "Appointment created successfully",
			"Timeslot": timeslot,
		})

		return

	}

	// If method is not POST or 'confirm' is not true, render the page without confirmation
	log.Println("Rendering appointment confirmation page without post confirmation.")
	tmpl.Execute(w, map[string]interface{}{
		"Timeslot": timeslot, // Show timeslot data when page is loaded via GET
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
		http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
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

// DeleteAppointment handles deleting an appointment
func DeleteAppointment(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Retrieve the appointmentID from the cookie
	cookie, err := r.Cookie("appointmentID")
	if err != nil || cookie.Value == "" {
		log.Println("Error retrieving appointmentID cookie:", err)
		http.Error(w, "Appointment not selected", http.StatusBadRequest)
		return
	}

	// Convert the appointmentID from string to int
	appointmentID, err := strconv.Atoi(cookie.Value)
	if err != nil {
		log.Printf("Error converting appointmentID to int: %v", err)
		http.Error(w, "Invalid appointment ID", http.StatusBadRequest)
		return
	}

	// Log the appointment ID for debugging
	log.Printf("Deleting appointment with ID: %d", appointmentID)

	// Call the model function to delete the appointment
	err = model.DeleteAppointment(db, appointmentID)
	if err != nil {
		log.Printf("Error deleting appointment: %v", err)
		http.Error(w, "Error deleting appointment", http.StatusInternalServerError)
		return
	}

	// Redirect to the appointments page or a confirmation page
	http.Redirect(w, r, "/view_appointments", http.StatusSeeOther)
}

// UpdateAppointment handles both displaying the update form (GET) and updating the appointment (POST)
func UpdateAppointment(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// If it's a GET request, render the update form with appointment details
	if r.Method == http.MethodGet {
		// Retrieve the appointmentID from the cookie
		cookie, err := r.Cookie("appointmentID")
		if err != nil || cookie.Value == "" {
			log.Println("Error retrieving appointmentID cookie:", err)
			http.Error(w, "Appointment not selected", http.StatusBadRequest)
			return
		}

		// Convert the appointmentID from string to int
		appointmentID, err := strconv.Atoi(cookie.Value)
		if err != nil {
			log.Printf("Error converting appointmentID to int: %v", err)
			http.Error(w, "Invalid appointment ID", http.StatusBadRequest)
			return
		}

		log.Printf("Retrieved appointmentID: %d", appointmentID)

		// Fetch the current appointment details from the database
		appointment, err := model.GetAppointmentByID(db, appointmentID)
		if err != nil {
			log.Printf("Error retrieving appointment from database: %v", err)
			http.Error(w, "Appointment not found", http.StatusInternalServerError)
			return
		}

		log.Printf("Retrieved appointment details: %+v", appointment) // Log the appointment details

		// Parse the template for the update page
		tmpl, err := template.ParseFiles("view/updateAppointment.html")
		if err != nil {
			log.Printf("Error parsing template: %v", err)
			http.Error(w, "Error parsing template", http.StatusInternalServerError)
			return
		}

		// Pass the appointment data to the template and render it
		err = tmpl.Execute(w, map[string]interface{}{
			"Appointment": appointment,
		})
		if err != nil {
			log.Printf("Error executing template: %v", err)
			http.Error(w, "Error rendering page", http.StatusInternalServerError)
			return
		}

	} else if r.Method == http.MethodPost {
		// If it's a POST request, update the appointment in the database
		// Retrieve the appointmentID from the cookie
		cookie, err := r.Cookie("appointmentID")
		if err != nil || cookie.Value == "" {
			log.Println("Error retrieving appointmentID cookie:", err)
			http.Error(w, "Appointment not selected", http.StatusBadRequest)
			return
		}
		appointmentID := cookie.Value
		log.Printf("Retrieved appointmentID: %s", appointmentID)

		// Retrieve the updated date and time from the form
		appointmentDate := r.FormValue("appointmentDate")
		appointmentTime := r.FormValue("appointmentTime")

		// Combine date and time into a single datetime
		combinedDateTime := appointmentDate + " " + appointmentTime

		// Parse the combined date and time into a Go time.Time object
		appointmentDateTime, err := time.Parse("2006-01-02 15:04", combinedDateTime)
		if err != nil {
			log.Printf("Error parsing appointment date/time: %v", err)
			http.Error(w, "Invalid date or time format", http.StatusBadRequest)
			return
		}

		// Update the appointment in the database
		err = model.UpdateAppointment(db, appointmentID, appointmentDateTime)
		if err != nil {
			log.Printf("Error updating appointment: %v", err)
			http.Error(w, "Error updating appointment", http.StatusInternalServerError)
			return
		}

		// Clear the appointmentID cookie after the update
		http.SetCookie(w, &http.Cookie{
			Name:    "appointmentID",
			Value:   "",
			Expires: time.Now().Add(-time.Hour), // Expire the cookie
			Path:    "/",
		})

		// Redirect to the appointments page after update
		http.Redirect(w, r, "/view_appointments", http.StatusSeeOther)
	}
}
