package http

import (
	"net/http"

	"github.com/gorilla/mux"
)

func NewRouter(customerHandler *CustomerHandler) *mux.Router {
    router := mux.NewRouter()
    
    // Enable CORS
    router.Use(corsMiddleware)
    
    // API routes
    api := router.PathPrefix("/api").Subrouter()
    
    // Customer routes
    api.HandleFunc("/customers", customerHandler.GetAllCustomers).Methods("GET", "OPTIONS")
    api.HandleFunc("/customers", customerHandler.CreateCustomer).Methods("POST", "OPTIONS")
    api.HandleFunc("/customers/{id}", customerHandler.GetCustomer).Methods("GET", "OPTIONS")
    api.HandleFunc("/customers/{id}", customerHandler.UpdateCustomer).Methods("PUT", "OPTIONS")
    api.HandleFunc("/customers/{id}", customerHandler.DeleteCustomer).Methods("DELETE", "OPTIONS")
    
    // Nationality routes
    api.HandleFunc("/nationalities", customerHandler.GetNationalities).Methods("GET", "OPTIONS")
    
    return router
}

func corsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        
        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }
        
        next.ServeHTTP(w, r)
    })
}