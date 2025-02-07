/*
CREATE DATABASE ElderlyAssessmentDB;
*/
USE ElderlyAssessmentDB;
/*
-- User Table
CREATE TABLE User (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    DateOfBirth DATE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    ContactNo VARCHAR(15) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    verification_token VARCHAR(255),
    is_verified BOOLEAN DEFAULT FALSE,
    reset_token VARCHAR(255)
);

-- Assessment Table
CREATE TABLE Assessment (
    AssessmentID INT PRIMARY KEY AUTO_INCREMENT,
    Description VARCHAR(255) NOT NULL,
    Type VARCHAR(255) NOT NULL 
);

-- Insert predefined assessments
INSERT INTO Assessment (Description, Type) VALUES 
('Raise your knee slightly and rate the easiness from 1 to 10', 'Mobility'),
('Do a squat from a standing position and rate the easiness from 1 to 10', 'Strength'),
('Balance on one leg and rate the easiness from 1 to 10', 'Balance');

-- Assessment Result Table (Linking Users & Assessments)
CREATE TABLE AssessmentResult (
    AssessmentResultID INT AUTO_INCREMENT PRIMARY KEY,
    UserID INT NOT NULL,
    AssessmentID INT NOT NULL,
    Scale INT NOT NULL CHECK (Scale BETWEEN 1 AND 10), 
    DateAdded DateTime NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (UserID) REFERENCES User(id) ON DELETE CASCADE,
    FOREIGN KEY (AssessmentID) REFERENCES Assessment(AssessmentID) ON DELETE CASCADE
);
*/
-- Appointment Table (Updated to include AssessmentResultID)
CREATE TABLE Appointment (
    AppointmentID INT AUTO_INCREMENT PRIMARY KEY,
    UserID INT NOT NULL,
    AppointmentDate DATETIME NOT NULL,
    Status ENUM('Scheduled', 'Completed', 'Cancelled') DEFAULT 'Scheduled',
    Priority ENUM('Low', 'Moderate', 'High', 'Urgent') DEFAULT 'Low',
    AssessmentResultID INT,
    FOREIGN KEY (UserID) REFERENCES User(id) ON DELETE CASCADE,
    FOREIGN KEY (AssessmentResultID) REFERENCES AssessmentResult(AssessmentResultID) ON DELETE SET NULL
);


-- Select data for validation
SELECT * FROM User;
SELECT * FROM Assessment;
SELECT * FROM AssessmentResult;
SELECT * FROM Appointment;

