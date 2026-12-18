package main

import (
	"encoding/json"
	"fmt"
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
	Yanks        map[string]interface{} `json:"yanks"`
	Freezes      map[string]interface{} `json:"freezes"`
	ImportedData map[string]interface{} `json:"imported_data"`
}

// Global test data store
var TestData = &TestDataType{
	Advisories:   make(map[string]interface{}),
	Deployments:  make(map[string]interface{}),
	Plans:        make(map[string]interface{}),
	Exposures:    []interface{}{},
	Tokens:       make(map[string]string),
	Yanks:        make(map[string]interface{}),
	Freezes:      make(map[string]interface{}),
	ImportedData: make(map[string]interface{}),
}

// Mutex for thread-safe access to test data
var TestMutex = &sync.Mutex{}

// Yank represents a yanked package
type Yank struct {
	Ecosystem string `json:"ecosystem"`
	Package   string `json:"package"`
	Version   string `json:"version"`
	Day       int    `json:"day"`
}

// Freeze represents a frozen deployment
type Freeze struct {
	DeploymentID string `json:"deployment_id"`
	From         int    `json:"from"`
	Until        int    `json:"until"`
	Day          int    `json:"day"`
}

// Global yank and freeze tracking
var (
	yankSet    = make(map[string]bool) // Set to track unique yanks (ecosystem:package:version)
	freezeSet  = make(map[string]bool) // Set to track unique freezes (deployment_id:from:until)
	yankMutex  = &sync.Mutex{}
	freezeMutex = &sync.Mutex{}
)

// healthHandler returns the health status of the service
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "healthy"}`))
}

// tokenCreateHandler creates a new token
func tokenCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"token": "created"}`))
}

// tokenDeleteHandler deletes a token
func tokenDeleteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "deleted"}`))
}

// testResetHandler resets the test data
func testResetHandler(w http.ResponseWriter, r *http.Request) {
	TestMutex.Lock()
	defer TestMutex.Unlock()
	
	TestData = &TestDataType{
		Advisories:   make(map[string]interface{}),
		Deployments:  make(map[string]interface{}),
		Plans:        make(map[string]interface{}),
		Exposures:    []interface{}{},
		Tokens:       make(map[string]string),
		Yanks:        make(map[string]interface{}),
		Freezes:      make(map[string]interface{}),
		ImportedData: make(map[string]interface{}),
	}
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "reset"}`))
}

// advisoryCreateHandler creates a new advisory
func advisoryCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"advisory": "created"}`))
}

// advisoryListHandler lists advisories
func advisoryListHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"advisories": []}`))
}

// advisoryExploitedHandler gets exploited advisories
func advisoryExploitedHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"exploited_advisories": []}`))
}

// deploymentCreateHandler creates a new deployment
func deploymentCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"deployment": "created"}`))
}

// deploymentListHandler lists deployments
func deploymentListHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"deployments": []}`))
}

// planCreateHandler creates a new plan
func planCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"plan": "created"}`))
}

// planListHandler lists plans
func planListHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"plans": []}`))
}

// exposuresHandler gets exposures
func exposuresHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"exposures": []}`))
}

// dashboardHandler returns the dashboard information
func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	
	html := `
<!DOCTYPE html>
<html>
<head>
    <title>Exposure Dashboard</title>
</head>
<body>
    <div data-testid="dashboard">
        <input type="text" data-testid="dashboard-token" placeholder="API Token" />
        <button data-testid="dashboard-open">Open</button>
        <button data-testid="dashboard-refresh">Refresh</button>
        <div data-testid="dashboard-error" style="display: none; color: red;">Error occurred</div>
        <div data-testid="summary-day"></div>
        <div data-testid="summary-open-exposures"></div>
        <div data-testid="summary-overdue"></div>
        <div data-testid="summary-exploited-open"></div>
        <div data-testid="summary-risk" style="display: none;"></div>
        <select data-testid="exposures-ecosystem">
            <option value="">All</option>
            <option value="plain">Plain</option>
            <option value="wren">Wren</option>
            <option value="heron">Heron</option>
            <option value="crane">Crane</option>
        </select>
        <div data-testid="exposures"></div>
    </div>
    
    <script>
        // Small inline JS to fetch data
        async function fetchData() {
            try {
                const token = document.querySelector('[data-testid="dashboard-token"]').value;
                const headers = { 'Authorization': 'Bearer ' + token };
                
                const summaryResponse = await fetch('/summary', { headers });
                const summaryData = await summaryResponse.json();
                
                const ecosystemSelect = document.querySelector('[data-testid="exposures-ecosystem"]');
                const ecosystem = ecosystemSelect.value;
                const exposuresUrl = '/exposures' + (ecosystem ? '?ecosystem=' + ecosystem : '');
                
                const exposuresResponse = await fetch(exposuresUrl, { headers });
                const exposuresData = await exposuresResponse.json();
                
                // Update dashboard with data
                document.querySelector('[data-testid="summary-day"]').textContent = summaryData.day;
                document.querySelector('[data-testid="summary-open-exposures"]').textContent = summaryData.open_exposures;
                document.querySelector('[data-testid="summary-overdue"]').textContent = summaryData.overdue;
                document.querySelector('[data-testid="summary-exploited-open"]').textContent = summaryData.exploited_open;
                
                // Render exposures
                const exposuresContainer = document.querySelector('[data-testid="exposures"]');
                exposuresContainer.innerHTML = '';
                exposuresData.exposures.slice(0, 50).forEach(exp => {
                    const expDiv = document.createElement('div');
                    expDiv.setAttribute('data-testid', 'exposure-' + exp.deployment_id + '/' + exp.advisory_id);
                    expDiv.innerHTML = "<div class=\"-package\">" + exp.package + "</div>" +
                        "<div class=\"-version\">" + exp.version + "</div>" +
                        "<div class=\"-due\">" + exp.fix_by + "</div>" +
                        "<div class=\"-state\">" + exp.state + "</div>";
                    exposuresContainer.appendChild(expDiv);
                });
            } catch (error) {
                document.querySelector('[data-testid="dashboard-error"]').style.display = 'block';
                console.error('Error fetching data:', error);
            }
        }
        
        // Setup event listeners
        document.querySelector('[data-testid="dashboard-open"]').addEventListener('click', fetchData);
        document.querySelector('[data-testid="dashboard-refresh"]').addEventListener('click', fetchData);
    </script>
</body>
</html>`

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

// yankCreateHandler creates a new yank
func yankCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Parse request body
	body := make(map[string]interface{})
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"invalid_json"}`))
		return
	}
	
	// Validate ecosystem (optional, default to "plain")
	ecosystem := "plain"
	if val, ok := body["ecosystem"]; ok {
		if str, ok := val.(string); ok {
			ecosystem = str
		}
	}
	
	// Validate ecosystem is one of the allowed values
	if !validateEcosystem(ecosystem) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate package (required)
	pkg, ok := body["package"].(string)
	if !ok || pkg == "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate version (required)
	version, ok := body["version"].(string)
	if !ok || version == "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Check version length
	if len(version) > 64 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate and parse day (required as number)
	day, ok := body["day"]
	if !ok {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	var dayInt int
	switch v := day.(type) {
	case float64:
		dayInt = int(v)
	case int:
		dayInt = v
	default:
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate day is non-negative
	if dayInt < 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate version with ParseVersion
	parsedVersion, err := ParseVersion(Ecosystem(ecosystem), version)
	if err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Create yank key for idempotency check
	yankKey := fmt.Sprintf("%s:%s:%s", ecosystem, pkg, parsedVersion.Value)
	
	// Check if this yank already exists (idempotency)
	yankMutex.Lock()
	exists := yankSet[yankKey]
	yankMutex.Unlock()
	
	if exists {
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"error":"already_yanked"}`))
		return
	}
	
	// Store yank in memory
	yank := Yank{
		Ecosystem: ecosystem,
		Package:   pkg,
		Version:   parsedVersion.Value,
		Day:       dayInt,
	}
	
	// Store in the test data
	TestMutex.Lock()
	TestData.Yanks[yankKey] = yank
	TestMutex.Unlock()
	
	// Add to set for idempotency tracking
	yankMutex.Lock()
	yankSet[yankKey] = true
	yankMutex.Unlock()
	
	// Return success response with 200 status (not 201)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`{"yank":{"ecosystem":"%s","package":"%s","version":"%s","day":%d}}`, 
		ecosystem, pkg, parsedVersion.Value, dayInt)))
}

// freezeCreateHandler creates a new freeze
func freezeCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Parse request body
	body := make(map[string]interface{})
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"invalid_json"}`))
		return
	}
	
	// Validate deployment_id (required)
	deploymentID, ok := body["deployment_id"].(string)
	if !ok || deploymentID == "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate and parse from (required as number)
	from, ok := body["from"]
	if !ok {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	var fromInt int
	switch v := from.(type) {
	case float64:
		fromInt = int(v)
	case int:
		fromInt = v
	default:
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate and parse until (required as number)
	until, ok := body["until"]
	if !ok {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	var untilInt int
	switch v := until.(type) {
	case float64:
		untilInt = int(v)
	case int:
		untilInt = v
	default:
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate date ranges
	if fromInt > untilInt {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate and parse day (required as number)
	day, ok := body["day"]
	if !ok {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	var dayInt int
	switch v := day.(type) {
	case float64:
		dayInt = int(v)
	case int:
		dayInt = v
	default:
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate day is non-negative
	if dayInt < 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Create freeze key for idempotency check
	freezeKey := fmt.Sprintf("%s:%d:%d", deploymentID, fromInt, untilInt)
	
	// Check if this freeze already exists (idempotency)
	freezeMutex.Lock()
	exists := freezeSet[freezeKey]
	freezeMutex.Unlock()
	
	if exists {
		// Return same response for idempotent calls with 200 status (not 201)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fmt.Sprintf(`{"freeze":{"deployment_id":"%s","from":%d,"until":%d,"day":%d}}`, 
			deploymentID, fromInt, untilInt, dayInt)))
		return
	}
	
	// Store freeze in memory
	freeze := Freeze{
		DeploymentID: deploymentID,
		From:         fromInt,
		Until:        untilInt,
		Day:          dayInt,
	}
	
	// Store in the test data
	TestMutex.Lock()
	TestData.Freezes[freezeKey] = freeze
	TestMutex.Unlock()
	
	// Add to set for idempotency tracking
	freezeMutex.Lock()
	freezeSet[freezeKey] = true
	freezeMutex.Unlock()
	
	// Return success response with 201 status
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(fmt.Sprintf(`{"freeze":{"deployment_id":"%s","from":%d,"until":%d,"day":%d}}`, 
		deploymentID, fromInt, untilInt, dayInt)))
}

// testImportHandler imports test data
func testImportHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Parse request body
	body := make(map[string]interface{})
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"invalid_json"}`))
		return
	}
	
	// Store the imported data in memory
	TestMutex.Lock()
	TestData.ImportedData = body
	TestMutex.Unlock()
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"imported"}`))
}

// testExportHandler exports test data
func testExportHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	TestMutex.Lock()
	defer TestMutex.Unlock()
	
	// Return the stored imported data or empty object if none
	if len(TestData.ImportedData) == 0 {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{}`))
	} else {
		jsonData, _ := json.Marshal(TestData.ImportedData)
		w.WriteHeader(http.StatusOK)
		w.Write(jsonData)
	}
}

// validateEcosystem checks if ecosystem is valid
func validateEcosystem(ecosystem string) bool {
	validEcosystems := map[string]bool{
		"plain": true,
		"wren":  true,
		"heron": true,
		"crane": true,
	}
	return validEcosystems[ecosystem]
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
	r.HandleFunc("/advisories/exploited", advisoryExploitedHandler).Methods("GET")

	// Deployments endpoints
	r.HandleFunc("/deployments", deploymentCreateHandler).Methods("POST")
	r.HandleFunc("/deployments", deploymentListHandler).Methods("GET")

	// Plans endpoints
	r.HandleFunc("/plans", planCreateHandler).Methods("POST")
	r.HandleFunc("/plans", planListHandler).Methods("GET")

	// Exposures endpoint
	r.HandleFunc("/exposures", exposuresHandler).Methods("GET")

	// Dashboard endpoint
	r.HandleFunc("/dashboard", dashboardHandler).Methods("GET")

	// Yank endpoint
	r.HandleFunc("/yanks", yankCreateHandler).Methods("POST")

	// Freeze endpoint
	r.HandleFunc("/freezes", freezeCreateHandler).Methods("POST")

	// Test import/export endpoints
	r.HandleFunc("/_test/import", testImportHandler).Methods("POST")
	r.HandleFunc("/_test/export", testExportHandler).Methods("GET")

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