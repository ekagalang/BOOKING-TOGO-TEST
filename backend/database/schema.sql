-- Database Schema for Customer, Family List, and Nationality

-- Create Nationality table
CREATE TABLE IF NOT EXISTS nationality (
    nationality_id INT PRIMARY KEY,
    nationality_name VARCHAR(50) NOT NULL,
    nationality_code CHAR(2) NOT NULL
);

-- Create Customer table
CREATE TABLE IF NOT EXISTS customer (
    cst_id INT PRIMARY KEY,
    nationality_id INT NOT NULL,
    cst_name CHAR(50) NOT NULL,
    cst_dob DATE NOT NULL,
    cst_phonenum VARCHAR(20) NOT NULL,
    cst_email VARCHAR(50) NOT NULL,
    FOREIGN KEY (nationality_id) REFERENCES nationality(nationality_id) ON DELETE RESTRICT
);

-- Create Family List table
CREATE TABLE IF NOT EXISTS family_list (
    fl_id INT PRIMARY KEY,
    cst_id INT NOT NULL,
    fl_relation VARCHAR(50) NOT NULL,
    fl_name VARCHAR(50) NOT NULL,
    fl_dob VARCHAR(50) NOT NULL,
    FOREIGN KEY (cst_id) REFERENCES customer(cst_id) ON DELETE CASCADE
);

-- Create sequences for auto increment (PostgreSQL way)
CREATE SEQUENCE IF NOT EXISTS nationality_id_seq START 1;
CREATE SEQUENCE IF NOT EXISTS cst_id_seq START 1;
CREATE SEQUENCE IF NOT EXISTS fl_id_seq START 1;

-- Set default values for primary keys to use sequences
ALTER TABLE nationality ALTER COLUMN nationality_id SET DEFAULT nextval('nationality_id_seq');
ALTER TABLE customer ALTER COLUMN cst_id SET DEFAULT nextval('cst_id_seq');
ALTER TABLE family_list ALTER COLUMN fl_id SET DEFAULT nextval('fl_id_seq');

-- Create indexes for better performance
CREATE INDEX idx_customer_nationality ON customer(nationality_id);
CREATE INDEX idx_family_customer ON family_list(cst_id);

-- Insert sample nationality data
INSERT INTO nationality (nationality_name, nationality_code) VALUES
    ('Indonesia', 'ID'),
    ('Malaysia', 'MY'),
    ('Singapore', 'SG'),
    ('Thailand', 'TH'),
    ('Philippines', 'PH'),
    ('Vietnam', 'VN'),
    ('Japan', 'JP'),
    ('Korea', 'KR'),
    ('China', 'CN'),
    ('United States', 'US'),
    ('United Kingdom', 'GB'),
    ('Australia', 'AU'),
    ('India', 'IN'),
    ('Germany', 'DE'),
    ('France', 'FR');