package controller

import (
	model "CNADAssignment2_T03_Team3/server"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

// GetClinicsHandler - Fetch all clinics from the database and return them as JSON
func GetClinicsHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	clinics, err := model.GetAllClinics(db)
	if err != nil {
		log.Printf("Database error: %v\n", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Debugging: Print clinics in console
	log.Printf("Clinics Data: %+v\n", clinics)

	// Send response as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clinics)
}

// GetClinicByIDHandler - Retrieve a single clinic by its ID
func GetClinicByIDHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	clinicIDStr := r.URL.Query().Get("id")
	if clinicIDStr == "" {
		http.Error(w, "Missing clinic ID", http.StatusBadRequest)
		return
	}

	clinicID, err := strconv.Atoi(clinicIDStr)
	if err != nil {
		http.Error(w, "Invalid clinic ID", http.StatusBadRequest)
		return
	}

	clinic, err := model.GetClinicByID(db, clinicID)
	if err != nil {
		log.Printf("Error retrieving clinic ID %d: %v", clinicID, err)
		http.Error(w, "Clinic not found", http.StatusNotFound)
		return
	}

	// Send response as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clinic)
}

// GetClinicByTimeslotHandler handles HTTP request to get clinic details for a given timeslot
func GetClinicByTimeslotHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	// Retrieve the cookie containing the selected timeslot
	timeslotCookie, err := r.Cookie("selected_timeslot")
	if err != nil {
		log.Println("Error retrieving timeslot cookie:", err)
		http.Error(w, "No timeslot selected", http.StatusBadRequest)
		return
	}

	// Convert the timeslot ID (which is stored as a string) to an integer
	timeslotInt, err := strconv.Atoi(timeslotCookie.Value)
	if err != nil || timeslotInt <= 0 {
		log.Printf("Error converting timeslotID to integer: %v", err)
		http.Error(w, "Invalid timeslot ID", http.StatusBadRequest)
		return
	}

	// Fetch the timeslot details from the database
	log.Printf("Fetching details for Timeslot ID: %d", timeslotInt)
	timeslot, err := model.GetTimeslotDetails(db, timeslotInt)
	if err != nil {
		log.Printf(" Error fetching timeslot details: %v", err)
		http.Error(w, "Timeslot not found", http.StatusNotFound)
		return
	}

	// Validate that ClinicID exists
	if timeslot.ClinicID == 0 {
		log.Println("Timeslot has no associated clinic")
		http.Error(w, "No clinic associated with this timeslot", http.StatusNotFound)
		return
	}

	// Fetch the clinic details based on the clinic ID linked to the timeslot
	log.Printf("Fetching clinic details for Clinic ID: %d", timeslot.ClinicID)
	clinic, err := model.GetClinicByID(db, timeslot.ClinicID)
	if err != nil {
		log.Printf("Error fetching clinic details for Clinic ID %d: %v", timeslot.ClinicID, err)
		http.Error(w, "Clinic not found", http.StatusNotFound)
		return
	}

	// Log and send the data as a JSON response
	log.Printf(" Sending Clinic Data: %+v", clinic)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clinic)
}
