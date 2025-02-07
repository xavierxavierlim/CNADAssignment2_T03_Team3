/*
CREATE DATABASE ElderlyAssessmentDB;

USE ElderlyAssessmentDB;

-- User Table
CREATE TABLE User (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    DateOfBirth DATE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    ContactNo VARCHAR(15) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    verification_token VARCHAR(255),
    is_verified BOOLEAN DEFAULT FALSE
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


INSERT INTO User (username, DateOfBirth, email, ContactNo, password_hash, verification_token, is_verified)
VALUES 
    ('john_doe', '1995-06-15', 'john.doe@example.com', '98765432', '5f4dcc3b5aa765d61d8327deb882cf99', NULL, TRUE),
    ('jane_smith', '1992-09-21', 'jane.smith@example.com', '91234567', 'e99a18c428cb38d5f260853678922e03', NULL, TRUE),
    ('alice_wonder', '1988-03-12', 'alice.wonder@example.com', '97654321', '6cb75f652a9b52798eb6cf2201057c73', NULL, TRUE),
    ('bob_builder', '2000-01-05', 'bob.builder@example.com', '96543210', '2b5c86d7f06a7f04e50a6bfc10b49127', NULL, TRUE),
    ('charlie_brown', '1998-07-30', 'charlie.brown@example.com', '92345678', '098f6bcd4621d373cade4e832627b4f6', NULL, TRUE);
*/

INSERT INTO User (username, DateOfBirth, email, ContactNo, password_hash, verification_token, is_verified)
VALUES 
    ('test_user', '2000-05-20', 'test@gmail.com', '91234567', '$2a$10$2bPqK.OHzSYoHSeBxfZv8e.0PtO8YZzRcyP0FgByDukOZT6vHKwQO', NULL, TRUE);

-- Select data for validation
SELECT * FROM User;
SELECT * FROM Assessment;
SELECT * FROM AssessmentResult;
