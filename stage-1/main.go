package main

import (
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

// TestData represents the in-memory test data store
type TestDataType struct {
	Advisories   map[string]interface{} `json:"advisories"`
	Deployments  map[string]interface{} `json:"deployments"`
	Plans        map[string]interface{} `json:"plans"`
	Exposures    []interface{}          `json:"exposures"`
	Tokens       map[string]string      `json:"tokens"`
}

// Global test data store
var TestData = &TestDataType{
	Advisories:   make(map[string]interface{}),
	Deployments:  make(map[string]interface{}),
	Plans:        make(map[string]interface{}),
	Exposures:    []interface{}{},
	Tokens:       make(map[string]string),
}

// Mutex for thread-safe access to test data
var TestMutex = &sync.Mutex{}

// healthHandler returns service health status
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "healthy"}`))
}

// tokenCreateHandler creates a new token
func tokenCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Generate a new token
	token := "token-" + time.Now().Format("20060102150405")
	
	// Store the token
	TestMutex.Lock()
	TestData.Tokens[token] = "active"
	TestMutex.Unlock()
	
	// Return the token
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"token": "` + token + `"}`))
}

// tokenDeleteHandler deletes a token
func tokenDeleteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Get the token from URL parameters
	vars := mux.Vars(r)
	token := vars["token"]
	
	// Delete the token
	TestMutex.Lock()
	delete(TestData.Tokens, token)
	TestMutex.Unlock()
	
	// Return success
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "deleted"}`))
}

// testResetHandler resets the test data
func testResetHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Reset all test data
	TestMutex.Lock()
	TestData = &TestDataType{
		Advisories:   make(map[string]interface{}),
		Deployments:  make(map[string]interface{}),
		Plans:        make(map[string]interface{}),
		Exposures:    []interface{}{},
		Tokens:       make(map[string]string),
	}
	TestMutex.Unlock()
	
	// Return success
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "reset"}`))
}

// advisoryCreateHandler creates a new advisory
func advisoryCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// For now, we'll just return success
	// In a real implementation, this would parse the request body and store the advisory
	
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status": "created"}`))
}

// advisoryListHandler lists all advisories
func advisoryListHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// For now, we'll return an empty list
	// In a real implementation, this would return stored advisories
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"advisories": {}}`))
}

// exploitedAdvisoryHandler returns exploited advisories
func exploitedAdvisoryHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// For now, we'll return an empty list
	// In a real implementation, this would return only exploited advisories
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"advisories": []}`))
}

// deploymentCreateHandler creates a new deployment
func deploymentCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// For now, we'll just return success
	// In a real implementation, this would parse the request body and store the deployment
	
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status": "created"}`))
}

// deploymentListHandler lists all deployments
func deploymentListHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// For now, we'll return an empty list
	// In a real implementation, this would return stored deployments
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"deployments": {}}`))
}

// deploymentScansHandler returns deployment scans
func deploymentScansHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// For now, we'll return an empty list
	// In a real implementation, this would return deployment scan results
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"scans": []}`))
}

// deploymentChangesHandler returns deployment changes
func deploymentChangesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// For now, we'll return an empty list
	// In a real implementation, this would return deployment changes
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"changes": []}`))
}

// exposuresHandler returns exposures
func exposuresHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"exposures": []}`))
}

// planCreateHandler creates a new plan
func planCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// For now, we'll just return success
	// In a real implementation, this would parse the request body and store the plan
	
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"status": "created"}`))
}

func main() {
	// Create a new router
	r := mux.NewRouter()

	// Health check endpoint
	r.HandleFunc("/health", healthHandler).Methods("GET")

	// Token management endpoints
	r.HandleFunc("/tokens", tokenCreateHandler).Methods("POST")
	r.HandleFunc("/tokens/{token}", tokenDeleteHandler).Methods("DELETE")

	// Test reset endpoint
	r.HandleFunc("/_test/reset", testResetHandler).Methods("POST")

	// Advisories endpoints
	r.HandleFunc("/advisories", advisoryCreateHandler).Methods("POST")
	r.HandleFunc("/advisories", advisoryListHandler).Methods("GET")
	r.HandleFunc("/advisories/exploited", exploitedAdvisoryHandler).Methods("GET")

	// Deployments endpoints
	r.HandleFunc("/deployments", deploymentCreateHandler).Methods("POST")
	r.HandleFunc("/deployments", deploymentListHandler).Methods("GET")
	r.HandleFunc("/deployments/scans", deploymentScansHandler).Methods("GET")
	r.HandleFunc("/deployments/changes", deploymentChangesHandler).Methods("GET")

	// Exposures endpoint
	r.HandleFunc("/exposures", exposuresHandler).Methods("GET")

	// Plans endpoint
	r.HandleFunc("/plans", planCreateHandler).Methods("POST")

	// Get port from environment variable or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Create server with timeout settings
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	log.Printf("Exposure service starting on port %s", port)
	log.Fatal(server.ListenAndServe())
}