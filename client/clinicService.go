package controller

import (
	model "CNADAssignment2_T03_Team3/server"
	"database/sql"
	"encoding/json"
	"html/template"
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

// RenderClinicsPage - Serve an HTML page displaying clinics on a map
func RenderClinicsPage(w http.ResponseWriter, r *http.Request, db *sql.DB) {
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

	// Parse and execute the HTML template, injecting the clinic data
	tmpl, err := template.ParseFiles("view/clinics.html")
	if err != nil {
		log.Printf("Template parsing error: %v\n", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, struct {
		Clinics []model.Clinic
	}{
		Clinics: clinics,
	})
	if err != nil {
		log.Printf("Template execution error: %v\n", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
