-- Initialize database tables for hospital middleware

-- Create staff table
CREATE TABLE IF NOT EXISTS staff (
    id SERIAL PRIMARY KEY,
    username VARCHAR(255) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    hospital VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Drop and recreate patient table with correct schema
DROP TABLE IF EXISTS patient;
CREATE TABLE patient (
    id SERIAL PRIMARY KEY,
    first_name_th VARCHAR(255),
    middle_name_th VARCHAR(255),
    last_name_th VARCHAR(255),
    first_name_en VARCHAR(255),
    middle_name_en VARCHAR(255),
    last_name_en VARCHAR(255),
    date_of_birth DATE,
    patient_hn VARCHAR(255),
    national_id VARCHAR(50),
    passport_id VARCHAR(50),
    phone_number VARCHAR(50),
    email VARCHAR(255),
    gender CHAR(1),
    hospital VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert some sample data
INSERT INTO staff (username, password, hospital) VALUES 
    ('admin', 'password123', 'General Hospital'),
    ('doctor1', 'password123', 'City Medical Center')
ON CONFLICT (username) DO NOTHING;

-- Insert sample patient data
INSERT INTO patient (first_name_th, middle_name_th, last_name_th, first_name_en, middle_name_en, last_name_en, date_of_birth, patient_hn, national_id, passport_id, phone_number, email, gender, hospital) VALUES 
    ('สมชาย', 'ใจดี', 'สุขสันต์', 'Somchai', 'Jaidee', 'Suksan', '1985-03-15', 'HN001', '1234567890123', NULL, '0812345678', 'somchai@email.com', 'M', 'General Hospital'),
    ('สมหญิง', 'รักดี', 'ใจเย็น', 'Somying', 'Rakdee', 'Jaiyen', '1990-07-22', 'HN002', '9876543210987', NULL, '0898765432', 'somying@email.com', 'F', 'General Hospital'),
    ('จอห์น', 'ไมเคิล', 'สมิธ', 'John', 'Michael', 'Smith', '1978-11-08', 'HN003', NULL, 'A12345678', '0654321098', 'john.smith@email.com', 'M', 'City Medical Center'),
    ('แมรี่', 'แอน', 'จอห์นสัน', 'Mary', 'Ann', 'Johnson', '1982-05-14', 'HN004', NULL, 'B87654321', '0643210987', 'mary.johnson@email.com', 'F', 'City Medical Center'); 