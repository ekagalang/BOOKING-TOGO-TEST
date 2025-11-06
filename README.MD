# Backend Developer Test - Customer Management System

Sistem manajemen customer dengan keluarga menggunakan Golang API (Clean Architecture + Gorilla Mux) dan Laravel Frontend.

## Tech Stack

- **Backend API**: Golang with Clean Architecture
- **Router**: Gorilla Mux
- **Frontend**: Laravel 9
- **Database**: PostgreSQL

## Database Schema

```
Customer (cst_id, nationality_id, cst_name, cst_dob, cst_phonenum, cst_email)
Family List (fl_id, cst_id, fl_relation, fl_name, fl_dob)
Nationality (nationality_id, nationality_name, nationality_code)
```

## Instalasi

### 1. Setup Database PostgreSQL

```bash
# Login ke PostgreSQL
psql -U postgres

# Create database
CREATE DATABASE customer_db;

# Connect ke database
\c customer_db

# Run schema.sql
\i /path/to/schema.sql
```

### 2. Setup Golang API

```bash
cd backend

# Install dependencies
go mod tidy

# Sesuaikan .env file dengan konfigurasi database Anda

# Run API
go run cmd/main.go
```

API akan berjalan di `http://localhost:8080`

### 3. Setup Laravel Frontend

```bash
cd frontend

# Install dependencies
composer install

# Copy .env
cp .env.example .env

# Generate app key
php artisan key:generate

# Sesuaikan .env dengan konfigurasi database dan API URL

# Run Laravel
php artisan serve
```

Frontend akan berjalan di `http://localhost:8000`

## API Endpoints

- `GET /api/customers` - Get all customers
- `POST /api/customers` - Create customer
- `GET /api/customers/{id}` - Get customer by ID
- `PUT /api/customers/{id}` - Update customer
- `DELETE /api/customers/{id}` - Delete customer
- `GET /api/nationalities` - Get all nationalities

## Features

- Clean Architecture (Golang)
- Gorilla Mux Router
- PostgreSQL Database
- CRUD Customer with Family Members
- Dynamic Add/Remove Family Form
- Laravel Form Validation
- Responsive UI with Bootstrap 5
