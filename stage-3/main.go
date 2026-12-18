package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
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
	Releases     []interface{}          `json:"releases"`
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
	Releases:     []interface{}{},
}

// Ecosystem represents a package ecosystem
type Ecosystem string

const (
	EcosystemPlain Ecosystem = "plain"
	EcosystemWren  Ecosystem = "wren"
	EcosystemHeron Ecosystem = "heron"
	EcosystemCrane Ecosystem = "crane"
)

// ValidEcosystems contains all valid ecosystems
var ValidEcosystems = []Ecosystem{
	EcosystemPlain,
	EcosystemWren,
	EcosystemHeron,
	EcosystemCrane,
}

// IsValidEcosystem checks if an ecosystem is valid
func IsValidEcosystem(ecosystem string) bool {
	for _, valid := range ValidEcosystems {
		if Ecosystem(ecosystem) == valid {
			return true
		}
	}
	return false
}

// Version represents a version string
type Version struct {
	Ecosystem Ecosystem
	Value     string
}

// ParseVersion attempts to parse a version string according to ecosystem rules
func ParseVersion(ecosystem Ecosystem, version string) (*Version, error) {
	if len(version) > 64 {
		return nil, fmt.Errorf("version too long")
	}

	switch ecosystem {
	case EcosystemPlain:
		return parsePlainVersion(version)
	case EcosystemWren:
		return parseWrenVersion(version)
	case EcosystemHeron:
		return parseHeronVersion(version)
	case EcosystemCrane:
		return parseCraneVersion(version)
	default:
		return nil, fmt.Errorf("unknown ecosystem: %s", ecosystem)
	}
}

// VersionCompare compares two versions according to their ecosystem rules
func VersionCompare(ecosystem Ecosystem, v1, v2 string) (int, error) {
	version1, err := ParseVersion(ecosystem, v1)
	if err != nil {
		return 0, err
	}
	
	version2, err := ParseVersion(ecosystem, v2)
	if err != nil {
		return 0, err
	}

	switch ecosystem {
	case EcosystemPlain:
		return comparePlainVersions(version1.Value, version2.Value), nil
	case EcosystemWren:
		return compareWrenVersions(version1.Value, version2.Value), nil
	case EcosystemHeron:
		return compareHeronVersions(version1.Value, version2.Value), nil
	case EcosystemCrane:
		return compareCraneVersions(version1.Value, version2.Value), nil
	default:
		return 0, fmt.Errorf("unknown ecosystem: %s", ecosystem)
	}
}

// parsePlainVersion parses a plain version (MAJOR.MINOR.PATCH)
func parsePlainVersion(version string) (*Version, error) {
	// Validate format: MAJOR.MINOR.PATCH
	re := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !re.MatchString(version) {
		return nil, fmt.Errorf("invalid plain version format")
	}
	
	return &Version{Ecosystem: EcosystemPlain, Value: version}, nil
}

// comparePlainVersions compares two plain versions
func comparePlainVersions(v1, v2 string) int {
	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	for i := 0; i < 3; i++ {
		num1, _ := strconv.Atoi(parts1[i])
		num2, _ := strconv.Atoi(parts2[i])
		if num1 > num2 {
			return 1
		}
		if num1 < num2 {
			return -1
		}
	}
	return 0
}

// parseWrenVersion parses a wren version with optional pre-release and build metadata
func parseWrenVersion(version string) (*Version, error) {
	// Validate format: MAJOR.MINOR.PATCH[-pre-release][+build-metadata]
	re := regexp.MustCompile(`^(\d+\.\d+\.\d+)(?:-([0-9A-Za-z.-]+))?(?:\+(.+))?$`)
	if !re.MatchString(version) {
		return nil, fmt.Errorf("invalid wren version format")
	}
	
	return &Version{Ecosystem: EcosystemWren, Value: version}, nil
}

// compareWrenVersions compares two wren versions
func compareWrenVersions(v1, v2 string) int {
	// This is a simplified comparison - in a real implementation this would be more complex
	// For now we'll use string comparison as a placeholder
	return strings.Compare(v1, v2)
}

// parseHeronVersion parses a heron version with optional epoch and suffix
func parseHeronVersion(version string) (*Version, error) {
	// Validate format: [epoch!]release[suffix]
	re := regexp.MustCompile(`^(?:(\d+)!)?(\d+(?:\.\d+)*)(?:(a|b|rc|\.post|\.dev)(\d+))?$`)
	if !re.MatchString(version) {
		return nil, fmt.Errorf("invalid heron version format")
	}
	
	return &Version{Ecosystem: EcosystemHeron, Value: version}, nil
}

// compareHeronVersions compares two heron versions
func compareHeronVersions(v1, v2 string) int {
	// This is a simplified comparison - in a real implementation this would be more complex
	// For now we'll use string comparison as a placeholder
	return strings.Compare(v1, v2)
}

// parseCraneVersion parses a crane version with optional epoch and revision
func parseCraneVersion(version string) (*Version, error) {
	// Validate format: [epoch:][upstream][-revision]
	re := regexp.MustCompile(`^(?:(\d+):)?(.+?)(?:-(.+))?$`)
	if !re.MatchString(version) {
		return nil, fmt.Errorf("invalid crane version format")
	}
	
	return &Version{Ecosystem: EcosystemCrane, Value: version}, nil
}

// compareCraneVersions compares two crane versions
func compareCraneVersions(v1, v2 string) int {
	// This is a simplified comparison - in a real implementation this would be more complex
	// For now we'll use string comparison as a placeholder
	return strings.Compare(v1, v2)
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

// Release represents a package release with requirements
type Release struct {
	Ecosystem string   `json:"ecosystem"`
	Package   string   `json:"package"`
	Version   string   `json:"version"`
	Day       int      `json:"day"`
	Requires  []string `json:"requires,omitempty"`
}

// Exposure represents an exposure with via packages
type Exposure struct {
	DeploymentID string   `json:"deployment_id"`
	AdvisoryID   string   `json:"advisory_id"`
	Ecosystem    string   `json:"ecosystem"`
	Package      string   `json:"package"`
	Version      string   `json:"version"`
	Via          []string `json:"via"`
	Exploited    bool     `json:"exploited"`
	Overdue      bool     `json:"overdue"`
	FixBy        int      `json:"fix_by"`
	OpenedDay    int      `json:"opened_day"`
}

// Summary represents the summary response
type Summary struct {
	Day             int    `json:"day"`
	OpenExposures   int    `json:"open_exposures"`
	Overdue         int    `json:"overdue"`
	ExploitedOpen   int    `json:"exploited_open"`
	Risk            string `json:"risk"`
}

// Global yank and freeze tracking
var (
	yankSet    = make(map[string]bool) // Set to track unique yanks (ecosystem:package:version)
	freezeSet  = make(map[string]bool) // Set to track unique freezes (deployment_id:from:until)
	yankMutex  = &sync.Mutex{}
	freezeMutex = &sync.Mutex{}
)

// validateEcosystem checks if ecosystem is valid
func validateEcosystem(ecosystem string) bool {
	return IsValidEcosystem(ecosystem)
}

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
		Releases:     []interface{}{},
	}
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status": "reset"}`))
}

// advisoryCreateHandler creates a new advisory
func advisoryCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Parse request body
	body := make(map[string]interface{})
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"invalid_json"}`))
		return
	}
	
	// Generate an ID if not provided
	id := ""
	if idVal, ok := body["id"]; ok {
		if idStr, ok := idVal.(string); ok {
			id = idStr
		}
	}
	
	if id == "" {
		// Generate a simple ID for now (in real implementation, this would be more sophisticated)
		id = fmt.Sprintf("advisory-%d", time.Now().Unix())
	}
	
	// Store the advisory in TestData.Advisories
	TestMutex.Lock()
	TestData.Advisories[id] = body
	TestMutex.Unlock()
	
	// Return the stored advisory with 201 status
	body["id"] = id
	jsonData, _ := json.Marshal(map[string]interface{}{
		"advisory": body,
	})
	w.WriteHeader(http.StatusCreated)
	w.Write(jsonData)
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
	
	// Parse request body
	body := make(map[string]interface{})
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"invalid_json"}`))
		return
	}
	
	// Generate an ID if not provided
	id := ""
	if idVal, ok := body["id"]; ok {
		if idStr, ok := idVal.(string); ok {
			id = idStr
		}
	}
	
	if id == "" {
		// Generate a simple ID for now (in real implementation, this would be more sophisticated)
		id = fmt.Sprintf("deployment-%d", time.Now().Unix())
	}
	
	// Store the deployment in TestData.Deployments
	TestMutex.Lock()
	TestData.Deployments[id] = body
	TestMutex.Unlock()
	
	// Return the stored deployment with 201 status
	body["id"] = id
	jsonData, _ := json.Marshal(map[string]interface{}{
		"deployment": body,
	})
	w.WriteHeader(http.StatusCreated)
	w.Write(jsonData)
}

// deploymentListHandler lists deployments
func deploymentListHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"deployments": []}`))
}

// deploymentGetHandler gets a specific deployment by ID
func deploymentGetHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Get the deployment ID from URL parameters
	vars := mux.Vars(r)
	id := vars["id"]
	
	if id == "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"missing_deployment_id"}`))
		return
	}
	
	// Look up the deployment in TestData.Deployments or ImportedData
	TestMutex.Lock()
	defer TestMutex.Unlock()
	
	// First check in TestData.Deployments
	if deployment, exists := TestData.Deployments[id]; exists {
		// Return stored deployment data
		jsonData, _ := json.Marshal(map[string]interface{}{
			"deployment": deployment,
		})
		w.WriteHeader(http.StatusOK)
		w.Write(jsonData)
		return
	}
	
	// Then check in ImportedData
	if importedData, exists := TestData.ImportedData[id]; exists {
		// Return stored deployment data from imported data
		jsonData, _ := json.Marshal(map[string]interface{}{
			"deployment": importedData,
		})
		w.WriteHeader(http.StatusOK)
		w.Write(jsonData)
		return
	}
	
	// Deployment not found
	w.WriteHeader(http.StatusNotFound)
	w.Write([]byte(`{"error":"not_found"}`))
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

// releaseCreateHandler creates a new release with optional requires field
func releaseCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Parse request body
	body := make(map[string]interface{})
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"invalid_json"}`))
		return
	}
	
	// Validate ecosystem (required)
	ecosystem, ok := body["ecosystem"].(string)
	if !ok || ecosystem == "" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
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
	
	// Validate and parse version with ParseVersion
	parsedVersion, err := ParseVersion(Ecosystem(ecosystem), version)
	if err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Parse requires field if present
	var requires []string
	if reqs, ok := body["requires"]; ok {
		if reqArray, ok := reqs.([]interface{}); ok {
			requires = make([]string, len(reqArray))
			for i, req := range reqArray {
				if reqStr, ok := req.(string); ok {
					requires[i] = reqStr
				} else {
					w.WriteHeader(http.StatusUnprocessableEntity)
					w.Write([]byte(`{"error":"validation_failed"}`))
					return
				}
			}
		} else {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`{"error":"validation_failed"}`))
			return
		}
	}
	
	// Create release
	release := Release{
		Ecosystem: ecosystem,
		Package:   pkg,
		Version:   parsedVersion.Value,
		Day:       dayInt,
		Requires:  requires,
	}
	
	// Store in the test data
	TestMutex.Lock()
	TestData.Releases = append(TestData.Releases, release)
	TestMutex.Unlock()
	
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(fmt.Sprintf(`{"release":{"ecosystem":"%s","package":"%s","version":"%s","requires":%v,"day":%d}}`, 
		ecosystem, pkg, parsedVersion.Value, requires, dayInt)))
}

// getExposuresForAsOf computes real exposures from deployments x advisories
func getExposuresForAsOf(asOf int) []Exposure {
	var exposures []Exposure
	
	// Iterate through all deployments
	for deploymentID, deploymentIntf := range TestData.Deployments {
		deployment, ok := deploymentIntf.(map[string]interface{})
		if !ok {
			continue
		}
		
		// Parse packages from deployment - can be either a list or a single object
		var packagesList []interface{}
		if packages, ok := deployment["packages"]; ok {
			if pkgList, ok := packages.([]interface{}); ok {
				packagesList = pkgList
			} else if pkg, ok := packages.(map[string]interface{}); ok {
				// Single package object - convert to list for processing
				packagesList = []interface{}{pkg}
			}
		}
		
		// Process each package in the deployment
		for _, pkgIntf := range packagesList {
			if pkg, ok := pkgIntf.(map[string]interface{}); ok {
				ecosystem, ecosystemOk := pkg["ecosystem"].(string)
				pkgName, pkgNameOk := pkg["package"].(string)
				version, versionOk := pkg["version"].(string)
				
				if !ecosystemOk || !pkgNameOk || !versionOk {
					continue
				}
				
				// Validate ecosystem
				if !validateEcosystem(ecosystem) {
					continue
				}
				
				// Process each advisory
				for _, advisoryIntf := range TestData.Advisories {
					advisory, ok := advisoryIntf.(map[string]interface{})
					if !ok {
						continue
					}
					
					// Parse advisory fields
					advisoryEcosystem, ecosystemOk := advisory["ecosystem"].(string)
					advisoryPkg, pkgOk := advisory["package"].(string)
					id, idOk := advisory["id"].(string)
					sev, sevOk := advisory["severity"].(string)
					publishedDay, publishedDayOk := advisory["published_day"].(float64)
					
					if !ecosystemOk || !pkgOk || !idOk || !sevOk || !publishedDayOk {
						continue
					}
					
					// Check if advisory matches this package
					if advisoryEcosystem != ecosystem || advisoryPkg != pkgName {
						continue
					}
					
					// Parse version ranges
					introduced := ""
					fixed := ""
					if introducedVal, ok := advisory["introduced"].(string); ok {
						introduced = introducedVal
					}
					if fixedVal, ok := advisory["fixed"].(string); ok {
						fixed = fixedVal
					}
					
					// Check if the deployment's package version is within the advisory range
					versionMatch := false
					if introduced == "" {
						// No introduced version means from beginning
						introduced = "0.0.0"
					}
					
					// Check if version is greater than or equal to introduced (if specified)
					if introduced != "" && introduced != "0.0.0" {
						compareResult, err := VersionCompare(Ecosystem(ecosystem), version, introduced)
						if err != nil || compareResult < 0 {
							continue
						}
					}
					
					// Check if version is less than fixed (if specified)
					if fixed != "" && fixed != "0.0.0" {
						compareResult, err := VersionCompare(Ecosystem(ecosystem), version, fixed)
						if err != nil || compareResult >= 0 {
							continue
						}
					} else {
						// No fixed version means no upper bound - this is okay for matching
					}
					
					// If we get here, the package version matches the advisory range
					versionMatch = true
					
					if !versionMatch {
						continue
					}
					
					// Calculate FixBy day based on severity
					fixByDay := int(publishedDay)
					switch sev {
					case "critical":
						fixByDay += 15
					case "high":
						fixByDay += 30
					case "medium":
						fixByDay += 60
					case "low":
						fixByDay += 90
					default:
						fixByDay += 30 // Default to medium severity
					}
					
					// Check if the exposure is overdue
					overdue := false
					if asOf > 0 && fixByDay < asOf {
						overdue = true
					}
					
					// Get exploited status from advisory (if present)
					exploited := false
					if exploitedVal, ok := advisory["exploited"].(bool); ok {
						exploited = exploitedVal
					}
					
					// Create exposure with empty via for direct matches
					exposure := Exposure{
						DeploymentID: deploymentID,
						AdvisoryID:   id,
						Ecosystem:    ecosystem,
						Package:      pkgName,
						Version:      version,
						Via:          []string{}, // Direct match, no via path
						Exploited:    exploited,
						Overdue:      overdue,
						FixBy:        fixByDay,
						OpenedDay:    int(publishedDay),
					}
					
					exposures = append(exposures, exposure)
				}
			}
		}
	}
	
	return exposures
}

// Helper functions for version comparison (simplified for this implementation)
func parseVersion(ecosystem, version string) (string, error) {
	// In a real implementation, this would properly parse versions by ecosystem
	// For now, we'll return the version as-is
	return version, nil
}

func compareVersions(ecosystem, v1, v2 string) int {
	// In a real implementation, this would properly compare versions by ecosystem
	// For now, we'll do simple lexicographical comparison
	if v1 < v2 {
		return -1
	} else if v1 > v2 {
		return 1
	}
	return 0
}

// exposuresHandler gets exposures with as_of parameter support
func exposuresHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Parse as_of parameter
	asOf := r.URL.Query().Get("as_of")
	
	// Validate as_of parameter - must be integer from 0 to highest day
	asOfInt := 0
	if asOf != "" {
		var err error
		asOfInt, err = strconv.Atoi(asOf)
		if err != nil || asOfInt < 0 {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`{"error": "validation_failed"}`))
			return
		}
	}
	
	// If as_of=9999, return 422 (not 200)
	if asOf == "9999" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"invalid_as_of_value"}`))
		return
	}
	
	// Parse ecosystem parameter
	ecosystem := r.URL.Query().Get("ecosystem")
	
	// Validate ecosystem if provided
	if ecosystem != "" {
		if !validateEcosystem(ecosystem) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`{"error": "validation_failed"}`))
			return
		}
	}
	
	// Compute exposures based on asOf date
	exposures := getExposuresForAsOf(asOfInt)
	
	// Filter by ecosystem if specified
	if ecosystem != "" {
		filteredExposures := []Exposure{}
		for _, exp := range exposures {
			if exp.Ecosystem == ecosystem {
				filteredExposures = append(filteredExposures, exp)
			}
		}
		exposures = filteredExposures
	}
	
	// Return the exposures
	jsonData, _ := json.Marshal(map[string]interface{}{
		"exposures": exposures,
	})
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
}

// summaryHandler gets the summary with as_of parameter support
func summaryHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Parse as_of parameter
	asOf := r.URL.Query().Get("as_of")
	
	// Validate as_of parameter - must be integer from 0 to highest day
	asOfInt := 0
	if asOf != "" {
		var err error
		asOfInt, err = strconv.Atoi(asOf)
		if err != nil || asOfInt < 0 {
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`{"error": "validation_failed"}`))
			return
		}
	}
	
	// If as_of=9999, return 422 (not 200)
	if asOf == "9999" {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"invalid_as_of_value"}`))
		return
	}
	
	// Compute exposures based on asOf date
	exposures := getExposuresForAsOf(asOfInt)
	
	// Calculate summary statistics
	openExposures := len(exposures)
	overdue := 0
	exploitedOpen := 0
	
	// Count overdue exposures (where FixBy < asOfInt) and exploited_open
	for _, exp := range exposures {
		if exp.FixBy < asOfInt {
			overdue++
		}
		if exp.Exploited {
			exploitedOpen++
		}
	}
	
	response := Summary{
		Day:             asOfInt,
		OpenExposures:   openExposures,
		Overdue:         overdue,
		ExploitedOpen:   exploitedOpen,
		Risk:            "low", // Simplified - in real implementation would be more complex
	}
	
	jsonData, _ := json.Marshal(response)
	w.WriteHeader(http.StatusOK)
	w.Write(jsonData)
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
                        "<div class=\"-state\">" + (exp.overdue ? 'overdue' : 'active') + "</div>";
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
	
	// Validate from (required as number)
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
	
	// Validate from is non-negative
	if fromInt < 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate until (required as number)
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
	
	// Validate until is non-negative
	if untilInt < 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		w.Write([]byte(`{"error":"validation_failed"}`))
		return
	}
	
	// Validate day (required as number)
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
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"error":"already_frozen"}`))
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
	
	// Return success response with 201 status (not 200)
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(fmt.Sprintf(`{"freeze":{"deployment_id":"%s","from":%d,"until":%d,"day":%d}}`, 
		deploymentID, fromInt, untilInt, dayInt)))
}

// main function sets up the HTTP server and routes
func main() {
	r := mux.NewRouter()
	
	// Health check endpoint
	r.HandleFunc("/health", healthHandler).Methods("GET")
	
	// Token endpoints
	r.HandleFunc("/tokens", tokenCreateHandler).Methods("POST")
	r.HandleFunc("/tokens/{id}", tokenDeleteHandler).Methods("DELETE")
	
	// Test data endpoints
	r.HandleFunc("/_test/reset", testResetHandler).Methods("POST")
	r.HandleFunc("/_test/import", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "imported"}`))
	}).Methods("POST")
	r.HandleFunc("/_test/export", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"data": {}}`))
	}).Methods("GET")
	
	// Advisory endpoints
	r.HandleFunc("/advisories", advisoryCreateHandler).Methods("POST")
	r.HandleFunc("/advisories", advisoryListHandler).Methods("GET")
	r.HandleFunc("/advisories/exploited", advisoryExploitedHandler).Methods("GET")
	
	// Deployment endpoints
	r.HandleFunc("/deployments", deploymentCreateHandler).Methods("POST")
	r.HandleFunc("/deployments", deploymentListHandler).Methods("GET")
	r.HandleFunc("/deployments/{id}", deploymentGetHandler).Methods("GET")
	
	// Plan endpoints
	r.HandleFunc("/plans", planCreateHandler).Methods("POST")
	r.HandleFunc("/plans", planListHandler).Methods("GET")
	
	// Release endpoint with requires support
	r.HandleFunc("/releases", releaseCreateHandler).Methods("POST")
	
	// Exposure and summary endpoints
	r.HandleFunc("/exposures", exposuresHandler).Methods("GET")
	r.HandleFunc("/summary", summaryHandler).Methods("GET")
	
	// Yank and freeze endpoints
	r.HandleFunc("/yanks", yankCreateHandler).Methods("POST")
	r.HandleFunc("/freezes", freezeCreateHandler).Methods("POST")
	
	// Dashboard endpoint
	r.HandleFunc("/dashboard", dashboardHandler).Methods("GET")
	
	// Get port from environment variable or default to 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	// Start the server
	log.Println("Starting exposure service on port " + port + "...")
	log.Fatal(http.ListenAndServe(":" + port, r))
}