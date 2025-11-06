package repository

import (
	"database/sql"
	"golang-api/domain"
)

type customerRepository struct {
    db *sql.DB
}

func NewCustomerRepository(db *sql.DB) domain.CustomerRepository {
    return &customerRepository{db: db}
}

func (r *customerRepository) Create(customer *domain.Customer) error {
    query := `INSERT INTO customer (cst_name, cst_dob, nationality_id, cst_phonenum, cst_email) 
              VALUES ($1, $2, $3, $4, $5) RETURNING cst_id`
    
    err := r.db.QueryRow(query, customer.CstName, customer.CstDob, customer.NationalityID,
        customer.CstPhoneNum, customer.CstEmail).Scan(&customer.CstID)
    
    return err
}

func (r *customerRepository) GetByID(id int) (*domain.Customer, error) {
    query := `SELECT cst_id, nationality_id, cst_name, cst_dob, cst_phonenum, cst_email 
              FROM customer WHERE cst_id = $1`
    
    customer := &domain.Customer{}
    err := r.db.QueryRow(query, id).Scan(
        &customer.CstID,
        &customer.NationalityID,
        &customer.CstName,
        &customer.CstDob,
        &customer.CstPhoneNum,
        &customer.CstEmail,
    )
    
    if err != nil {
        return nil, err
    }
    
    return customer, nil
}

func (r *customerRepository) GetAll() ([]domain.Customer, error) {
    query := `SELECT cst_id, nationality_id, cst_name, cst_dob, cst_phonenum, cst_email 
              FROM customer ORDER BY cst_id DESC`
    
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var customers []domain.Customer
    for rows.Next() {
        var customer domain.Customer
        err := rows.Scan(
            &customer.CstID,
            &customer.NationalityID,
            &customer.CstName,
            &customer.CstDob,
            &customer.CstPhoneNum,
            &customer.CstEmail,
        )
        if err != nil {
            return nil, err
        }
        customers = append(customers, customer)
    }
    
    return customers, nil
}

func (r *customerRepository) Update(customer *domain.Customer) error {
    query := `UPDATE customer SET nationality_id = $1, cst_name = $2, cst_dob = $3, 
              cst_phonenum = $4, cst_email = $5 WHERE cst_id = $6`
    
    _, err := r.db.Exec(query, customer.NationalityID, customer.CstName, customer.CstDob,
        customer.CstPhoneNum, customer.CstEmail, customer.CstID)
    
    return err
}

func (r *customerRepository) Delete(id int) error {
    query := `DELETE FROM customer WHERE cst_id = $1`
    _, err := r.db.Exec(query, id)
    return err
}

// Family Repository
type familyRepository struct {
    db *sql.DB
}

func NewFamilyRepository(db *sql.DB) domain.FamilyRepository {
    return &familyRepository{db: db}
}

func (r *familyRepository) CreateBatch(families []domain.Family) error {
    if len(families) == 0 {
        return nil
    }
    
    tx, err := r.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()
    
    query := `INSERT INTO family_list (cst_id, fl_relation, fl_name, fl_dob) 
              VALUES ($1, $2, $3, $4)`
    
    for _, family := range families {
        _, err := tx.Exec(query, family.CstID, family.FlRelation, family.FlName, family.FlDob)
        if err != nil {
            return err
        }
    }
    
    return tx.Commit()
}

func (r *familyRepository) GetByCstID(cstID int) ([]domain.Family, error) {
    query := `SELECT fl_id, cst_id, fl_relation, fl_name, fl_dob 
              FROM family_list WHERE cst_id = $1`
    
    rows, err := r.db.Query(query, cstID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var families []domain.Family
    for rows.Next() {
        var family domain.Family
        err := rows.Scan(
            &family.FlID,
            &family.CstID,
            &family.FlRelation,
            &family.FlName,
            &family.FlDob,
        )
        if err != nil {
            return nil, err
        }
        families = append(families, family)
    }
    
    return families, nil
}

func (r *familyRepository) DeleteByCstID(cstID int) error {
    query := `DELETE FROM family_list WHERE cst_id = $1`
    _, err := r.db.Exec(query, cstID)
    return err
}