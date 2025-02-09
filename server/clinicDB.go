package model

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

// Clinic represents the clinic location structure
type Clinic struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	ContactNo string  `json:"contact_no"`
	Distance  float64 `json:"distance"`
}

// **GetAllClinics** - Retrieves all clinics from the database
func GetAllClinics(db *sql.DB) ([]Clinic, error) {
	rows, err := db.Query("SELECT id, name, address, latitude, longitude, contact_no, distance FROM Clinic")
	if err != nil {
		log.Printf("Error fetching clinics: %v\n", err)
		return nil, err
	}
	defer rows.Close()

	var clinics []Clinic
	for rows.Next() {
		var c Clinic
		err := rows.Scan(&c.ID, &c.Name, &c.Address, &c.Latitude, &c.Longitude, &c.ContactNo, &c.Distance)
		if err != nil {
			log.Printf("Error scanning clinic data: %v\n", err)
			continue
		}
		clinics = append(clinics, c)
	}
	return clinics, nil
}

// **GetClinicByID** - Retrieves a single clinic by its ID
func GetClinicByID(db *sql.DB, id int) (*Clinic, error) {
	var clinic Clinic
	err := db.QueryRow("SELECT id, name, address, latitude, longitude, contact_no, distance FROM Clinic WHERE id = ?", id).
		Scan(&clinic.ID, &clinic.Name, &clinic.Address, &clinic.Latitude, &clinic.Longitude, &clinic.ContactNo, &clinic.Distance)

	if err != nil {
		log.Printf("Error fetching clinic by ID %d: %v\n", id, err)
		return nil, err
	}
	return &clinic, nil
}

// **GetClinicsHandler** - HTTP handler to return clinics as JSON
func GetClinicsHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	clinics, err := GetAllClinics(db)
	if err != nil {
		http.Error(w, "Failed to fetch clinic data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clinics)
}

// Function to retrieve clinic details based on a timeslot ID
func GetClinicByTimeslot(db *sql.DB, timeslotID int) (*Clinic, error) {
	var clinic Clinic
	err := db.QueryRow(`
        SELECT c.id, c.name, c.address, c.latitude, c.longitude, c.contact_no, c.distance
        FROM Clinic c
        JOIN Timeslot t ON c.id = t.ClinicID
        WHERE t.TimeslotID = ?`, timeslotID).
		Scan(&clinic.ID, &clinic.Name, &clinic.Address, &clinic.Latitude, &clinic.Longitude, &clinic.ContactNo, &clinic.Distance)

	if err != nil {
		log.Printf("Error fetching clinic for timeslot %d: %v", timeslotID, err)
		return nil, err
	}

	log.Printf("✅ Clinic Retrieved: %+v", clinic) // Debugging Log
	return &clinic, nil
}
