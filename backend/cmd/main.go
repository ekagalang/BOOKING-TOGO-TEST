package main

import (
	"golang-api/config"
	"golang-api/delivery/http"
	"golang-api/repository"
	"golang-api/usecase"
	"log"
	nethttp "net/http"
)

func main() {
    // Load configuration
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }
    defer cfg.DB.Close()
    
    // Initialize repositories
    customerRepo := repository.NewCustomerRepository(cfg.DB)
    familyRepo := repository.NewFamilyRepository(cfg.DB)
    nationalityRepo := repository.NewNationalityRepository(cfg.DB)
    
    // Initialize usecase
    customerUsecase := usecase.NewCustomerUsecase(customerRepo, familyRepo, nationalityRepo)
    
    // Initialize handler
    customerHandler := http.NewCustomerHandler(customerUsecase)
    
    // Setup router
    router := http.NewRouter(customerHandler)
    
    // Start server
    port := config.GetServerPort()
    log.Printf("Server starting on port %s", port)
    log.Fatal(nethttp.ListenAndServe(":"+port, router))
}