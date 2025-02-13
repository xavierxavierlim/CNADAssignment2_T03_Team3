package controller

import (
	model "CNADAssignment2_T03_Team3/server"
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"
)

func AssessmentHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method == http.MethodGet {
		userIDCookie, err := r.Cookie("userID")

		if err != nil {
			log.Println("Error retrieving user_id cookie:", err)
			http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
			return
		}

		// Decode the cookie value (if encoding was applied)
		decodedUserID, err := decodeCookie(userIDCookie.Value) // Make sure to create this function
		if err != nil {
			http.Error(w, "Failed to decode user ID", http.StatusBadRequest)
			return
		}

		// Convert userID from string to int
		userID, err := strconv.Atoi(decodedUserID)
		if err != nil {
			http.Error(w, "Invalid user ID format", http.StatusBadRequest)
			return
		}

		log.Println("Decoded user_id:", userID)

		// Fetch assessments using the model function
		assessments, err := model.GetAssessments(db)
		if err != nil {
			log.Printf("Error retrieving assessments: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// Parse the assessment template
		tmpl, err := template.ParseFiles("view/assessment.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// Serve the assessment page with the assessments data
		err = tmpl.Execute(w, struct {
			Assessments []model.Assessment
		}{
			Assessments: assessments,
		})
		if err != nil {
			log.Printf("Template execution error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
		}
	}
}

func AssessmentResultHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method == http.MethodPost {
		userIDCookie, err := r.Cookie("userID")

		if err != nil {
			log.Println("Error retrieving user_id cookie:", err)
			http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
			return
		}

		// Decode the cookie value (if encoding was applied)
		decodedUserID, err := decodeCookie(userIDCookie.Value) // Make sure to create this function
		if err != nil {
			http.Error(w, "Failed to decode user ID", http.StatusBadRequest)
			return
		}

		// Convert userID from string to int
		userID, err := strconv.Atoi(decodedUserID)
		if err != nil {
			http.Error(w, "Invalid user ID format", http.StatusBadRequest)
			return
		}
		// Debugging: Log the retrieved userID
		fmt.Printf("UserID retrieved from cookie: %d\n", userID)

		// Now Parse the form
		err = r.ParseForm()
		if err != nil {
			http.Error(w, "Error parsing form", http.StatusInternalServerError)
			return
		}

		// Get all the assessment IDs from the form
		assessmentIDs := r.Form["assessment_id[]"]

		// Debugging: Log the number of assessment IDs
		fmt.Printf("Number of assessment IDs: %d\n", len(assessmentIDs))

		// Get the current date and time + 8 hours for Singapore time
		dateAdded := time.Now().Add(8 * time.Hour)

		// Ensure assessments are present
		if len(assessmentIDs) == 0 {
			http.Error(w, "No assessments found", http.StatusBadRequest)
			return
		}

		totalScale := 0
		totalAssignments := len(assessmentIDs)

		// Loop through each assessment ID and rating
		for _, assessmentIDStr := range assessmentIDs {
			// Convert assessmentID from string to int
			assessmentID, err := strconv.Atoi(assessmentIDStr)
			if err != nil {
				// If conversion fails, return an error
				fmt.Printf("Invalid assessment ID: %s\n", assessmentIDStr)
				http.Error(w, fmt.Sprintf("Invalid assessment ID: %s", assessmentIDStr), http.StatusBadRequest)
				return
			}

			ratingName := "rating_" + assessmentIDStr
			rating := r.FormValue(ratingName)

			// Debugging: Log the rating retrieved for each assessment
			fmt.Printf("Retrieved rating for assessment ID %d: %s\n", assessmentID, rating)

			// Parse the scale to an integer
			scaleInt, err := strconv.Atoi(rating)
			if err != nil || scaleInt < 1 || scaleInt > 10 {
				fmt.Printf("Invalid rating value for assessment ID %d: %s\n", assessmentID, rating)
				http.Error(w, "Invalid rating scale", http.StatusBadRequest)
				return
			}

			totalScale += scaleInt

			// Debugging: Log values before inserting
			fmt.Printf("Inserting: UserID = %d, AssessmentID = %d, Scale = %d, DateAdded = %s\n", userID, assessmentID, scaleInt, dateAdded)

			// Call model function to insert the assessment result
			err = model.PostAssessmentResults(db, userID, assessmentID, scaleInt, dateAdded)
			if err != nil {
				// If error inserting the result, send error response
				http.Error(w, fmt.Sprintf("Failed to insert assessment result for AssessmentID %d", assessmentID), http.StatusInternalServerError)
				return
			}

			// Debugging: Log success for each insert
			fmt.Printf("Successfully inserted result for AssessmentID %d\n", assessmentID)
		}

		// Ensure proper float division
		averageScore := float64(totalScale) / float64(totalAssignments)
		fmt.Printf("Average Score: %.2f\n", averageScore)

		// Convert averageScore to string for storing in the cookie
		averageScoreStr := fmt.Sprintf("%.2f", averageScore)

		// Set the average score cookie
		http.SetCookie(w, &http.Cookie{
			Name:     "averageScore",
			Value:    averageScoreStr,
			Path:     "/",
			HttpOnly: true, // Prevents JavaScript access for security
		})

		// Set the low score message cookie (if applicable)
		if averageScore > 0 && averageScore < 4 {
			http.SetCookie(w, &http.Cookie{
				Name:     "message",
				Value:    "Based on your most recent assessment, we recommend seeking further assessment at a nearby clinic.",
				Path:     "/",
				HttpOnly: true,
			})
			http.Redirect(w, r, "http://localhost:8082/avail_timeslots", http.StatusSeeOther)
			return

		} else if averageScore > 4 {
			// Delete the lowScoreMessage cookie by setting an expired date
			http.SetCookie(w, &http.Cookie{
				Name:     "message",
				Value:    "Based on your most recent assessment, you are doing well physically! Keep it up! :)",
				Path:     "/",
				HttpOnly: true,
			})
		}

		// Debugging: Log successful cookie setting
		fmt.Println("Cookies set successfully. Redirecting to home.")

		// Debugging: Log successful redirection
		fmt.Println("All assessments inserted successfully. Redirecting to home.")
		http.Redirect(w, r, "http://localhost:8080/home", http.StatusSeeOther)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func AssessmentResultsHistoryHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	if r.Method == http.MethodGet {
		userIDCookie, err := r.Cookie("userID")

		if err != nil {
			log.Println("Error retrieving user_id cookie:", err)
			http.Redirect(w, r, "http://localhost:8080/login", http.StatusSeeOther)
			return
		}

		// Decode the cookie value (if encoding was applied)
		decodedUserID, err := decodeCookie(userIDCookie.Value) // Make sure to create this function
		if err != nil {
			http.Error(w, "Failed to decode user ID", http.StatusBadRequest)
			return
		}

		// Convert userID from string to int
		userID, err := strconv.Atoi(decodedUserID)
		if err != nil {
			http.Error(w, "Invalid user ID format", http.StatusBadRequest)
			return
		}
		// Debugging: Log the retrieved userID
		fmt.Printf("UserID retrieved from cookie: %d\n", userID)

		// Call the model function to fetch assessment history
		assessmentResults, err := model.GetAssessmentResultsHistory(db, userID)
		if err != nil {
			log.Printf("Database error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// Debugging: Log the number of results retrieved
		fmt.Printf("Retrieved %d assessment results for UserID %d\n", len(assessmentResults), userID)

		// Parse the assessment template
		tmpl, err := template.ParseFiles("view/assessmenthistory.html")
		if err != nil {
			log.Printf("Template parsing error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
			return
		}

		// Serve the assessment page with the assessments data
		err = tmpl.Execute(w, struct {
			AssessmentResults []model.AssessmentResult
		}{
			AssessmentResults: assessmentResults,
		})
		if err != nil {
			log.Printf("Template execution error: %v\n", err)
			http.Error(w, "Internal server error.", http.StatusInternalServerError)
		}
	}
}
