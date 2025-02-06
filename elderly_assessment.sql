--database tbc
CREATE DATABASE UserServiceDB;
USE UserServiceDB;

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

-- Assessment table not supposed to be under UserServiceDB, only here for testing
CREATE TABLE Assessment (
    AssessmentID INT PRIMARY KEY,
    Description VARCHAR(255) NOT NULL,
    Type VARCHAR(255) NOT NULL 
);
INSERT INTO Assessment VALUES (1, 'Raise your knee slightly and rate the easiness from 1 to 10', 'Mobility');
INSERT INTO Assessment VALUES (2, 'Do a squat from a standing position and rate the easiness from 1 to 10', 'Strength');
INSERT INTO Assessment VALUES (3, 'Balance on one leg and rate the easiness from 1 to 10', 'Balance');

-- Assessment Results table not supposed to be under UserServiceDB, only here for testing
CREATE TABLE AssessmentResult (
    AssessmentResultID INT AUTO_INCREMENT PRIMARY KEY,
    UserID INT NOT NULL,
    AssessmentID INT NOT NULL,
    Scale INT NOT NULL, 
    DateAdded DateTime NOT NULL,
    FOREIGN KEY (UserID) REFERENCES UserServiceDB.User(id), 
    FOREIGN KEY (AssessmentID) REFERENCES AssessmentServiceDB.Assessment(AssessmentID)
);
SELECT * FROM AssessmentResult;

CREATE DATABASE AssessmentServiceDB;
USE AssessmentServiceDB;

CREATE TABLE Assessment (
    AssessmentID INT PRIMARY KEY,
    Description VARCHAR(255) NOT NULL,
    Type VARCHAR(255) NOT NULL 
);

INSERT INTO Assessment VALUES (1, 'Raise your knee slightly and rate the easiness from 1 to 10', 'Mobility');
INSERT INTO Assessment VALUES (2, 'Do a squat from a standing position and rate the easiness from 1 to 10', 'Strength');
INSERT INTO Assessment VALUES (3, 'Balance on one leg and rate the easiness from 1 to 10', 'Balance');


CREATE DATABASE AssessmentResultServiceDB;
USE AssessmentResultDB;

CREATE TABLE AssessmentResult (
    AssessmentResultID INT AUTO_INCREMENT PRIMARY KEY,
    UserID INT NOT NULL,
    AssessmentID INT NOT NULL,
    Scale INT NOT NULL, 
    DateAdded DateTime NOT NULL,
    FOREIGN KEY (UserID) REFERENCES UserServiceDB.User(id), 
    FOREIGN KEY (AssessmentID) REFERENCES AssessmentServiceDB.Assessment(AssessmentID)
);
