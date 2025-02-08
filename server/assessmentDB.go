package model

import (
	"database/sql"
	"log"
	"time"
)

// Assessment struct represents a user in the system with assessment details
type Assessment struct {
	AssessmentID int
	Description  string
	Type         string
}

type AssessmentResult struct {
	AssessmentResultID int
	UserID             int
	AssessmentID       int
	Scale              int
	DateAdded          time.Time
	Description        string
	Type               string
}

// GetAssessments retrieves all assessments from the database.
func GetAssessments(db *sql.DB) ([]Assessment, error) {
	rows, err := db.Query("SELECT AssessmentID, Description, Type FROM Assessment")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assessments []Assessment
	for rows.Next() {
		var assessment Assessment
		if err := rows.Scan(&assessment.AssessmentID, &assessment.Description, &assessment.Type); err != nil {
			return nil, err
		}
		assessments = append(assessments, assessment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return assessments, nil
}

func PostAssessmentResults(db *sql.DB, UserID int, AssessmentID int, Scale int, DateAdded time.Time) error {
	result, err := db.Exec(`
        INSERT INTO AssessmentResult (UserID, AssessmentID, Scale, DateAdded) 
        VALUES (?, ?, ?, ?)`,
		UserID, AssessmentID, Scale, DateAdded,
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
	log.Printf("User created successfully: RowsAffected=%d", rowsAffected)

	return nil
}

func GetAssessmentResultsHistory(db *sql.DB, UserID int) ([]AssessmentResult, error) {
	rows, err := db.Query(`SELECT ar.AssessmentResultID, ar.UserID, ar.AssessmentID, ar.Scale, ar.DateAdded, a.Description, a.Type FROM AssessmentResult ar
	INNER JOIN Assessment a ON ar.AssessmentID = a.AssessmentID WHERE UserID = ? ORDER BY ar.DateAdded DESC, a.Type ASC`, UserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assessmentResults []AssessmentResult
	for rows.Next() {
		var assessmentResult AssessmentResult
		if err := rows.Scan(&assessmentResult.AssessmentResultID, &assessmentResult.UserID, &assessmentResult.AssessmentID, &assessmentResult.Scale, &assessmentResult.DateAdded, &assessmentResult.Description, &assessmentResult.Type); err != nil {
			return nil, err
		}
		assessmentResults = append(assessmentResults, assessmentResult)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return assessmentResults, nil
}
