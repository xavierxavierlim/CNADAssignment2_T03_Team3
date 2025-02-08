/*
CREATE DATABASE ElderlyAssessmentDB;
*/


USE ElderlyAssessmentDB;

SET SQL_SAFE_UPDATES = 0;
-- Delete all rows using a WHERE clause with a key column (e.g., TimeslotID)
DELETE FROM Timeslot;
SET SQL_SAFE_UPDATES = 1;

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
INSERT INTO Assessment (Description, Type) VALUES ('Sit in a chair and stand up without using your hands', 'Mobility');
INSERT INTO Assessment (Description, Type) VALUES ('Lift one foot and rotate your ankle in circles', 'Mobility');
INSERT INTO Assessment (Description, Type) VALUES ('Lift one leg 45 degrees to the side while holding onto a chair for support', 'Balance');
INSERT INTO Assessment (Description, Type) VALUES ('Walk slowly backward in a straight line', 'Balance');
INSERT INTO Assessment (Description, Type) VALUES ('Push against a wall while keeping your body straight', 'Strength');
INSERT INTO Assessment (Description, Type) VALUES ('Step onto a low platform or stair with one leg and step back down 5 times', 'Strength');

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

-- Timeslot Table
CREATE TABLE Timeslot (
    TimeslotID INT AUTO_INCREMENT PRIMARY KEY,
    StartTime DATETIME NOT NULL,
    EndTime DATETIME NOT NULL,
    IsAvailable BOOLEAN DEFAULT TRUE -- To track if the timeslot is available
);

-- Appointment Table (Updated)
CREATE TABLE Appointment (
    AppointmentID INT AUTO_INCREMENT PRIMARY KEY,
    UserID INT NOT NULL,
    AppointmentDate DATETIME NOT NULL,
    Status ENUM('Scheduled', 'Completed', 'Cancelled') DEFAULT 'Scheduled',
    Priority ENUM('Low', 'Moderate', 'High', 'Urgent') DEFAULT 'Low',
    AssessmentResultID INT,
    TimeslotID INT, -- Foreign Key to link the appointment with a timeslot
    FOREIGN KEY (UserID) REFERENCES User(id) ON DELETE CASCADE,
    FOREIGN KEY (AssessmentResultID) REFERENCES AssessmentResult(AssessmentResultID) ON DELETE SET NULL,
    FOREIGN KEY (TimeslotID) REFERENCES Timeslot(TimeslotID) ON DELETE SET NULL -- Link to Timeslot Table
);


-- Appointment 1 for UserID = 3 (Scheduled)
INSERT INTO Appointment (UserID, AppointmentDate, Status, Priority, AssessmentResultID)
VALUES
(1, '2025-03-01 10:00:00', 'Scheduled', 'High', NULL);

*/

/*
-- Insert appointments for UserID = 1
INSERT INTO Appointment (UserID, AppointmentDate, Status, Priority, AssessmentResultID, TimeslotID)
VALUES
(1, '2025-03-01 10:00:00', 'Scheduled', 'High', NULL, 1),  -- Links to Timeslot 1
(1, '2025-03-01 11:00:00', 'Scheduled', 'Moderate', NULL, 2), -- Links assessmentto Timeslot 2
(1, '2025-03-01 14:00:00', 'Scheduled', 'Low', NULL, 3),  -- Links to Timeslot 3
(1, '2025-03-01 15:00:00', 'Scheduled', 'Urgent', NULL, 4); -- Links to Timeslot 4

SELECT AppointmentID, UserID, AppointmentDate, Status, Priority, AssessmentResultID FROM Appointment WHERE UserID = 3;
*/

/*
-- Insert new 1-hour timeslots with SGT times
INSERT INTO Timeslot (StartTime, EndTime)
VALUES
(CONVERT_TZ('2025-03-01 10:00:00', '+00:00', '+08:00'), CONVERT_TZ('2025-03-01 11:00:00', '+00:00', '+08:00')),
(CONVERT_TZ('2025-03-01 11:00:00', '+00:00', '+08:00'), CONVERT_TZ('2025-03-01 12:00:00', '+00:00', '+08:00')),
(CONVERT_TZ('2025-03-01 14:00:00', '+00:00', '+08:00'), CONVERT_TZ('2025-03-01 15:00:00', '+00:00', '+08:00')),
(CONVERT_TZ('2025-03-01 15:00:00', '+00:00', '+08:00'), CONVERT_TZ('2025-03-01 16:00:00', '+00:00', '+08:00'));

*/
-- Select data for validation
SELECT * FROM User;
SELECT * FROM Assessment;
SELECT * FROM AssessmentResult;
SELECT * FROM Timeslot;

