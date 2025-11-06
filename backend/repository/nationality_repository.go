package repository

import (
	"database/sql"
	"golang-api/domain"
)

type nationalityRepository struct {
    db *sql.DB
}

func NewNationalityRepository(db *sql.DB) domain.NationalityRepository {
    return &nationalityRepository{db: db}
}

func (r *nationalityRepository) GetAll() ([]domain.Nationality, error) {
    query := `SELECT nationality_id, nationality_name, nationality_code FROM nationality ORDER BY nationality_name`
    
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var nationalities []domain.Nationality
    for rows.Next() {
        var nationality domain.Nationality
        err := rows.Scan(&nationality.NationalityID, &nationality.NationalityName, &nationality.NationalityCode)
        if err != nil {
            return nil, err
        }
        nationalities = append(nationalities, nationality)
    }
    
    return nationalities, nil
}