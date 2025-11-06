package domain

type Customer struct {
	CstID         int      `json:"cst_id"`
	NationalityID int      `json:"nationality_id"`
	CstName       string   `json:"cst_name"`
	CstDob        string   `json:"cst_dob"`
	CstPhoneNum   string   `json:"cst_phonenum"`
	CstEmail      string   `json:"cst_email"`
	FamilyList    []Family `json:"family_list,omitempty"`
}

type Nationality struct {
	NationalityID   int    `json:"nationality_id"`
	NationalityName string `json:"nationality_name"`
	NationalityCode string `json:"nationality_code"`
}

type CustomerRepository interface {
	Create(customer *Customer) error
	GetByID(id int) (*Customer, error)
	GetAll() ([]Customer, error)
	Update(customer *Customer) error
	Delete(id int) error
}

type NationalityRepository interface {
	GetAll() ([]Nationality, error)
}