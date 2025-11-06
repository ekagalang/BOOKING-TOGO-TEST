package usecase

import (
	"errors"
	"golang-api/domain"
)

type CustomerUsecase struct {
    customerRepo    domain.CustomerRepository
    familyRepo      domain.FamilyRepository
    nationalityRepo domain.NationalityRepository
}

func NewCustomerUsecase(cr domain.CustomerRepository, fr domain.FamilyRepository, nr domain.NationalityRepository) *CustomerUsecase {
    return &CustomerUsecase{
        customerRepo:    cr,
        familyRepo:      fr,
        nationalityRepo: nr,
    }
}

func (u *CustomerUsecase) CreateCustomer(customer *domain.Customer) error {
    // Validate customer data
    if customer.CstName == "" || customer.CstEmail == "" {
        return errors.New("name and email are required")
    }
    
    // Create customer
    err := u.customerRepo.Create(customer)
    if err != nil {
        return err
    }
    
    // Create family members if any
    if len(customer.FamilyList) > 0 {
        for i := range customer.FamilyList {
            customer.FamilyList[i].CstID = customer.CstID
        }
        err = u.familyRepo.CreateBatch(customer.FamilyList)
        if err != nil {
            return err
        }
    }
    
    return nil
}

func (u *CustomerUsecase) GetCustomerByID(id int) (*domain.Customer, error) {
    customer, err := u.customerRepo.GetByID(id)
    if err != nil {
        return nil, err
    }
    
    // Get family members
    families, err := u.familyRepo.GetByCstID(id)
    if err != nil {
        return nil, err
    }
    customer.FamilyList = families
    
    return customer, nil
}

func (u *CustomerUsecase) GetAllCustomers() ([]domain.Customer, error) {
    customers, err := u.customerRepo.GetAll()
    if err != nil {
        return nil, err
    }
    
    // Get family members for each customer
    for i := range customers {
        families, err := u.familyRepo.GetByCstID(customers[i].CstID)
        if err != nil {
            return nil, err
        }
        customers[i].FamilyList = families
    }
    
    return customers, nil
}

func (u *CustomerUsecase) UpdateCustomer(customer *domain.Customer) error {
    // Validate customer data
    if customer.CstName == "" || customer.CstEmail == "" {
        return errors.New("name and email are required")
    }
    
    // Update customer
    err := u.customerRepo.Update(customer)
    if err != nil {
        return err
    }
    
    // Delete existing family members
    err = u.familyRepo.DeleteByCstID(customer.CstID)
    if err != nil {
        return err
    }
    
    // Create new family members
    if len(customer.FamilyList) > 0 {
        for i := range customer.FamilyList {
            customer.FamilyList[i].CstID = customer.CstID
        }
        err = u.familyRepo.CreateBatch(customer.FamilyList)
        if err != nil {
            return err
        }
    }
    
    return nil
}

func (u *CustomerUsecase) DeleteCustomer(id int) error {
    return u.customerRepo.Delete(id)
}

func (u *CustomerUsecase) GetAllNationalities() ([]domain.Nationality, error) {
    return u.nationalityRepo.GetAll()
}