/*
CREATE DATABASE ElderlyAssessmentDB;

*/

USE ElderlyAssessmentDB;

/*
SET SQL_SAFE_UPDATES = 0;
-- Delete all rows using a WHERE clause with a key column (e.g., TimeslotID)
DELETE FROM Clinic;
SET SQL_SAFE_UPDATES = 1;
*/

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

CREATE TABLE Clinic (    
	id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,    
    address VARCHAR(255) NOT NULL,
    latitude DECIMAL(10, 7) NOT NULL,    
    longitude DECIMAL(10, 7) NOT NULL,
    contact_no VARCHAR(20) NOT NULL,    
    distance FLOAT DEFAULT 0  
);

-- Timeslot Table (with ClinicID foreign key)
CREATE TABLE Timeslot (
    TimeslotID INT AUTO_INCREMENT PRIMARY KEY,
    StartTime DATETIME NOT NULL,
    EndTime DATETIME NOT NULL,
    IsAvailable BOOLEAN DEFAULT TRUE,  -- To track if the timeslot is available
    ClinicID INT,  -- Foreign Key to link the timeslot to a clinic
    FOREIGN KEY (ClinicID) REFERENCES Clinic(id) ON DELETE CASCADE
);


-- Appointment Table (Updated with TimeslotID and Clinic linkage)
CREATE TABLE Appointment (
    AppointmentID INT AUTO_INCREMENT PRIMARY KEY,
    UserID INT NOT NULL,
    AppointmentDate DATETIME NOT NULL,
    Status ENUM('Scheduled', 'Completed', 'Cancelled') DEFAULT 'Scheduled',
    Priority ENUM('Low', 'Moderate', 'High', 'Urgent') DEFAULT 'Low',
    AssessmentResultID INT,
    TimeslotID INT,  -- Foreign Key to link the appointment with a timeslot
    ClinicID INT,    -- Optional: Direct reference to Clinic if needed
    FOREIGN KEY (UserID) REFERENCES User(id) ON DELETE CASCADE,
    FOREIGN KEY (AssessmentResultID) REFERENCES AssessmentResult(AssessmentResultID) ON DELETE SET NULL,
    FOREIGN KEY (TimeslotID) REFERENCES Timeslot(TimeslotID) ON DELETE SET NULL,  -- Link to Timeslot Table
    FOREIGN KEY (ClinicID) REFERENCES Clinic(id) ON DELETE CASCADE  -- Link to Clinic Table (optional, if needed directly)
);
*/
/*
-- Appointment 1 for UserID = 3 (Scheduled)
INSERT INTO Appointment (UserID, AppointmentDate, Status, Priority, AssessmentResultID)
VALUES
(1, '2025-03-01 10:00:00', 'Scheduled', 'High', NULL);
*/


/*
-- Insert appointments for UserID = 1 and link them to specific timeslots
INSERT INTO Appointment (UserID, AppointmentDate, Status, Priority, AssessmentResultID, TimeslotID, ClinicID)
VALUES
(1, '2025-03-01 10:00:00', 'Scheduled', 'High', NULL, 1, 1),  -- Links to Timeslot 1 (HealthCare Clinic)
(1, '2025-03-01 11:00:00', 'Scheduled', 'Moderate', NULL, 2, 2), -- Links to Timeslot 2 (FamilyCare Medical)
(1, '2025-03-01 14:00:00', 'Scheduled', 'Low', NULL, 3, 3),  -- Links to Timeslot 3 (Downtown Dental)
(1, '2025-03-01 15:00:00', 'Scheduled', 'Urgent', NULL, 4, 4); -- Links to Timeslot 4 (GoodLife Clinic)
*/

/*
-- Insert new clinic locations
INSERT INTO Clinic (name, address, latitude, longitude, contact_no) VALUES
('HealthCare Clinic', '123 Wellness St, Singapore', 1.3521, 103.8198, '+65 6123 4567'),
('FamilyCare Medical', '456 Orchard Rd, Singapore', 1.3042, 103.8318, '+65 6234 5678'),
('Downtown Dental', '789 Marina Bay, Singapore', 1.2803, 103.8516, '+65 6345 6789'),
('GoodLife Clinic', '101 Bukit Timah, Singapore', 1.3294, 103.8021, '+65 6456 7890'),
('Elite Eye Center', '202 Vision Ave, Singapore', 1.3223, 103.8475, '+65 6567 8901'),
('Chang Clinic', '1 Jalan Anak Bukit B1-08/09/10 ', 1.3410, 103.7750, '+65 6232 3467'),
('Toh Yi Medical Clinic', '18 Toh Yi Drive #01-107', 1.3350, 103.7740, '+65 6234 5678'),
('Mandarin Medical Centre', '66 Jalan Jurong Kechil', 1.3400, 103.7720, '+65 6345 6789'),
('Cheong Medical Clinic', '76 Jalan Jurong Kechil', 1.3410, 103.7710, '+65 6456 7890'),
('Bukit Timah Nam Sang Clinic', '80 Jalan Jurong Kechil', 1.3420, 103.7700, '+65 6567 8901');
*/

/*
-- Insert new 1-hour timeslots with SGT times and link to clinics
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-03-01 02:00:00', '2025-03-01 03:00:00', 1),  -- HealthCare Clinic
('2025-03-01 03:00:00', '2025-03-01 04:00:00', 2),  -- FamilyCare Medical
('2025-03-01 06:00:00', '2025-03-01 07:00:00', 3),  -- Downtown Dental
('2025-03-01 07:00:00', '2025-03-01 08:00:00', 4);  -- GoodLife Clinic
*/
/*
-- Insert new 1-hour timeslots on February 28, 2025, with SGT times and link to clinics
-- HealthCare Clinic (ClinicID = 1)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-28 02:00:00', '2025-02-28 03:00:00', 1),  -- HealthCare Clinic
('2025-02-28 03:00:00', '2025-02-28 04:00:00', 1),  -- HealthCare Clinic
('2025-02-28 04:00:00', '2025-02-28 05:00:00', 1),  -- HealthCare Clinic
('2025-02-28 05:00:00', '2025-02-28 06:00:00', 1);  -- HealthCare Clinic

-- FamilyCare Medical (ClinicID = 2)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-28 03:00:00', '2025-02-28 04:00:00', 2),  -- FamilyCare Medical
('2025-02-28 04:00:00', '2025-02-28 05:00:00', 2),  -- FamilyCare Medical
('2025-02-28 05:00:00', '2025-02-28 06:00:00', 2),  -- FamilyCare Medical
('2025-02-28 06:00:00', '2025-02-28 07:00:00', 2);  -- FamilyCare Medical

-- Downtown Dental (ClinicID = 3)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-28 06:00:00', '2025-02-28 07:00:00', 3),  -- Downtown Dental
('2025-02-28 07:00:00', '2025-02-28 08:00:00', 3),  -- Downtown Dental
('2025-02-28 08:00:00', '2025-02-28 09:00:00', 3),  -- Downtown Dental
('2025-02-28 09:00:00', '2025-02-28 10:00:00', 3);  -- Downtown Dental

-- GoodLife Clinic (ClinicID = 4)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-28 07:00:00', '2025-02-28 08:00:00', 4),  -- GoodLife Clinic
('2025-02-28 08:00:00', '2025-02-28 09:00:00', 4),  -- GoodLife Clinic
('2025-02-28 09:00:00', '2025-02-28 10:00:00', 4),  -- GoodLife Clinic
('2025-02-28 10:00:00', '2025-02-28 11:00:00', 4);  -- GoodLife Clinic

-- Elite Eye Center (ClinicID = 5)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-28 08:00:00', '2025-02-28 09:00:00', 5),  -- Elite Eye Center
('2025-02-28 09:00:00', '2025-02-28 10:00:00', 5),  -- Elite Eye Center
('2025-02-28 10:00:00', '2025-02-28 11:00:00', 5),  -- Elite Eye Center
('2025-02-28 11:00:00', '2025-02-28 12:00:00', 5);  -- Elite Eye Center

-- Chang Clinic (ClinicID = 6)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-28 08:00:00', '2025-02-28 09:00:00', 6),  -- Chang Clinic
('2025-02-28 09:00:00', '2025-02-28 10:00:00', 6),  -- Chang Clinic
('2025-02-28 10:00:00', '2025-02-28 11:00:00', 6),  -- Chang Clinic
('2025-02-28 11:00:00', '2025-02-28 12:00:00', 6);  -- Chang Clinic

-- Toh Yi Medical Clinic (ClinicID = 7)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-28 09:00:00', '2025-02-28 10:00:00', 7),  -- Toh Yi Medical Clinic
('2025-02-28 10:00:00', '2025-02-28 11:00:00', 7),  -- Toh Yi Medical Clinic
('2025-02-28 11:00:00', '2025-02-28 12:00:00', 7),  -- Toh Yi Medical Clinic
('2025-02-28 12:00:00', '2025-02-28 13:00:00', 7);  -- Toh Yi Medical Clinic

-- Mandarin Medical Centre (ClinicID = 8)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-28 09:00:00', '2025-02-28 10:00:00', 8),  -- Mandarin Medical Centre
('2025-02-28 10:00:00', '2025-02-28 11:00:00', 8),  -- Mandarin Medical Centre
('2025-02-28 11:00:00', '2025-02-28 12:00:00', 8),  -- Mandarin Medical Centre
('2025-02-28 12:00:00', '2025-02-28 13:00:00', 8);  -- Mandarin Medical Centre

-- Cheong Medical Clinic (ClinicID = 9)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-28 09:00:00', '2025-02-28 10:00:00', 9),  -- Cheong Medical Clinic
('2025-02-28 10:00:00', '2025-02-28 11:00:00', 9),  -- Cheong Medical Clinic
('2025-02-28 11:00:00', '2025-02-28 12:00:00', 9),  -- Cheong Medical Clinic
('2025-02-28 12:00:00', '2025-02-28 13:00:00', 9);  -- Cheong Medical Clinic

-- Bukit Timah Nam Sang Clinic (ClinicID = 10)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-28 10:00:00', '2025-02-28 11:00:00', 10),  -- Bukit Timah Nam Sang Clinic
('2025-02-28 11:00:00', '2025-02-28 12:00:00', 10),  -- Bukit Timah Nam Sang Clinic
('2025-02-28 12:00:00', '2025-02-28 13:00:00', 10),  -- Bukit Timah Nam Sang Clinic
('2025-02-28 13:00:00', '2025-02-28 14:00:00', 10);  -- Bukit Timah Nam Sang Clinic
*/
-- Bukit Timah Nam Sang Clinic (ClinicID = 10)
INSERT INTO Timeslot (StartTime, EndTime, ClinicID)
VALUES
('2025-02-25 10:00:00', '2025-02-25 11:00:00', 10),  -- Bukit Timah Nam Sang Clinic
('2025-02-25 11:00:00', '2025-02-25 12:00:00', 10),  -- Bukit Timah Nam Sang Clinic
('2025-02-25 12:00:00', '2025-02-25 13:00:00', 10),  -- Bukit Timah Nam Sang Clinic
('2025-02-25 13:00:00', '2025-02-25 14:00:00', 10);  -- Bukit Timah Nam Sang Clinic
-- Select data for validation
SELECT * FROM User;
SELECT * FROM Assessment;
SELECT * FROM AssessmentResult;
SELECT * FROM Timeslot;
SELECT * FROM Clinic;
SELECT * FROM Appointment;



