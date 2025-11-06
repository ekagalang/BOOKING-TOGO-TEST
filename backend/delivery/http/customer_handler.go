package http

import (
	"encoding/json"
	"golang-api/domain"
	"golang-api/usecase"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type CustomerHandler struct {
    customerUsecase *usecase.CustomerUsecase
}

func NewCustomerHandler(cu *usecase.CustomerUsecase) *CustomerHandler {
    return &CustomerHandler{customerUsecase: cu}
}

type Response struct {
    Status  string      `json:"status"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

func (h *CustomerHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {
    var customer domain.Customer
    err := json.NewDecoder(r.Body).Decode(&customer)
    if err != nil {
        respondWithError(w, http.StatusBadRequest, "Invalid request payload")
        return
    }
    
    err = h.customerUsecase.CreateCustomer(&customer)
    if err != nil {
        respondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }
    
    respondWithJSON(w, http.StatusCreated, Response{
        Status:  "success",
        Message: "Customer created successfully",
        Data:    customer,
    })
}

func (h *CustomerHandler) GetCustomer(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        respondWithError(w, http.StatusBadRequest, "Invalid customer ID")
        return
    }
    
    customer, err := h.customerUsecase.GetCustomerByID(id)
    if err != nil {
        respondWithError(w, http.StatusNotFound, "Customer not found")
        return
    }
    
    respondWithJSON(w, http.StatusOK, Response{
        Status:  "success",
        Message: "Customer retrieved successfully",
        Data:    customer,
    })
}

func (h *CustomerHandler) GetAllCustomers(w http.ResponseWriter, r *http.Request) {
    customers, err := h.customerUsecase.GetAllCustomers()
    if err != nil {
        respondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }
    
    respondWithJSON(w, http.StatusOK, Response{
        Status:  "success",
        Message: "Customers retrieved successfully",
        Data:    customers,
    })
}

func (h *CustomerHandler) UpdateCustomer(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        respondWithError(w, http.StatusBadRequest, "Invalid customer ID")
        return
    }
    
    var customer domain.Customer
    err = json.NewDecoder(r.Body).Decode(&customer)
    if err != nil {
        respondWithError(w, http.StatusBadRequest, "Invalid request payload")
        return
    }
    
    customer.CstID = id
    err = h.customerUsecase.UpdateCustomer(&customer)
    if err != nil {
        respondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }
    
    respondWithJSON(w, http.StatusOK, Response{
        Status:  "success",
        Message: "Customer updated successfully",
        Data:    customer,
    })
}

func (h *CustomerHandler) DeleteCustomer(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        respondWithError(w, http.StatusBadRequest, "Invalid customer ID")
        return
    }
    
    err = h.customerUsecase.DeleteCustomer(id)
    if err != nil {
        respondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }
    
    respondWithJSON(w, http.StatusOK, Response{
        Status:  "success",
        Message: "Customer deleted successfully",
    })
}

func (h *CustomerHandler) GetNationalities(w http.ResponseWriter, r *http.Request) {
    nationalities, err := h.customerUsecase.GetAllNationalities()
    if err != nil {
        respondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }
    
    respondWithJSON(w, http.StatusOK, Response{
        Status:  "success",
        Message: "Nationalities retrieved successfully",
        Data:    nationalities,
    })
}

func respondWithError(w http.ResponseWriter, code int, message string) {
    respondWithJSON(w, code, Response{
        Status:  "error",
        Message: message,
    })
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
    response, _ := json.Marshal(payload)
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)
    w.Write(response)
}